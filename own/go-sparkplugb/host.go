// SPDX-License-Identifier: MIT

package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"fmt"
	"os/signal"
	"sort"
	"sync"
	"syscall"
	"time"

	sparkplugb "github.com/otfabric/go-sparkplugb"
	"github.com/otfabric/go-sparkplugb/host"
	"github.com/otfabric/go-sparkplugb/mqtt"
	"github.com/otfabric/go-sparkplugb/payload"
	pb "github.com/otfabric/go-sparkplugb/proto"
	"github.com/otfabric/go-sparkplugb/topic"
	"google.golang.org/protobuf/proto"
)

// hostRole is the primary host application: go-sparkplugb's host.App.
type hostRole struct {
	app *host.App

	mu      sync.Mutex
	members map[string]string // template definition + "\x00" + member -> datatype, from births
	bdSeqs  map[string]uint32 // group + "/" + edge node -> datatype of the bdSeq metric of its NBIRTH

	appliedMu sync.Mutex
	applied   map[string][]*applied // group + "/" + edge node -> its messages, in order, not yet reported
	pending   *applied              // the message the library's handler is applying
}

// applied is a message of an edge node and the state the library left the
// edge node in when it had applied it. The library calls the handlers on a
// delivery worker of its own, after the transport's goroutine has gone on to
// later messages, so the state GetNode returns when a handler runs can hold
// a later seq, aliases or datatypes than the message's.
type applied struct {
	typ, device string
	sum         [sha256.Size]byte // of the message's metrics (metricsSum)
	done        chan struct{}     // closed once node is set
	node        *host.EdgeNodeState
}

// appliedWait bounds how long a handler waits for the transport's goroutine
// to record the state of its message (the rest of the library's handler).
const appliedWait = time.Second

// maxApplied bounds the messages kept per edge node: those whose handler has
// not run yet, at most sparkplugb.MaxQueuedNotifications, and those that were
// applied without a handler call (dropped), which the next handler call of
// the edge node discards.
const maxApplied = 2 * sparkplugb.MaxQueuedNotifications

func runHost(f flags) int {
	hostID := f.str("host-id", "")
	lost := make(chan error, 1)
	paho := mqtt.NewPahoTransport()
	paho.ConnectTimeout = time.Duration(f.int("connect-timeout-ms", 10000)) * time.Millisecond
	h, err := newHostRole(paho, f, func(err error) {
		select {
		case lost <- err:
		default:
		}
	})
	if err != nil {
		diag("host: %v", err)
		return exitFailed
	}
	app := h.app
	if err := serveControl(f.str("control-socket", defaultSocket), map[string]handler{
		"send-command": h.sendCommand, "request-rebirth": h.requestRebirth, "nodes": h.nodes,
	}); err != nil {
		diag("control socket: %v", err)
		return exitFailed
	}
	ctx, cancel := context.WithTimeout(context.Background(), paho.ConnectTimeout+opTimeout)
	err = app.Connect(ctx)
	cancel()
	if err != nil {
		diag("connect: %v", err)
		return exitConnect
	}
	if err := writeReady(f.str("ready-file", defaultReady)); err != nil {
		diag("ready file: %v", err)
		return exitFailed
	}
	emit("ready", field{"adapter", adapter}, field{"hostId", hostID})

	stop, cancelStop := signal.NotifyContext(context.Background(), syscall.SIGTERM, syscall.SIGINT)
	defer cancelStop()
	select {
	case <-stop.Done():
		ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
		if err := app.Close(ctx); err != nil {
			diag("stop: %v", err)
		}
		cancel()
		emit("stopped")
		return 0
	case err := <-lost:
		emit("connection-lost", field{"detail", err.Error()})
		return exitFailed
	}
}

// newHostRole is the host role on the transport inner, through the tap that
// reports a connection lost on its own to onLost and the rebirths the host
// requests on its own as rebirth-requested events.
func newHostRole(inner mqtt.Transport, f flags, onLost func(error)) (*hostRole, error) {
	hostID := f.str("host-id", "")
	h := &hostRole{members: map[string]string{}, bdSeqs: map[string]uint32{}, applied: map[string][]*applied{}}
	tr := &tap{inner: inner, onPublish: h.published, onMessage: h.arrived, onApplied: h.recordApplied, onLost: onLost}
	app, err := host.New(tr, host.Config{
		HostID:        hostID,
		BrokerURL:     f.str("broker", ""),
		ClientID:      f.str("client-id", fmt.Sprintf("%s-host-%s", adapter, hostID)),
		Logger:        stderrLogger{},
		OnNodeBirth:   h.nodeBirth,
		OnDeviceBirth: h.deviceBirth,
		OnNodeData:    h.nodeData,
		OnDeviceData:  h.deviceData,
		OnNodeDeath:   h.nodeDeath,
		OnDeviceDeath: h.deviceDeath,
	})
	if err != nil {
		return nil, err
	}
	h.app = app
	return h, nil
}

// callKey marks the context of the publishes of the host's operations
// (send-command, request-rebirth): see published.
type callKey struct{}

func forCall(ctx context.Context) context.Context { return context.WithValue(ctx, callKey{}, true) }

// published sees each message the host published. go-sparkplugb has no
// callback for the rebirths its host requests on its own (a seq gap, a
// reorder timeout, a message of an edge node without a birth): an NCMD with
// Node Control/Rebirth true that no operation published is one, the
// rebirth-requested event. Its reason is unknown-node when the host holds no
// birth of the edge node as the request goes out, seq-gap otherwise.
func (h *hostRole) published(ctx context.Context, t string, data []byte) {
	if ctx.Value(callKey{}) != nil {
		return
	}
	tp, err := topic.Parse(t)
	if err != nil || tp.Type != topic.NCMD {
		return
	}
	p, err := payload.Decode(data)
	if err != nil || !asksRebirth(p.GetMetrics()) {
		return
	}
	reason := "seq-gap"
	if h.app.GetNode(tp.GroupID, tp.EdgeNodeID) == nil {
		reason = "unknown-node"
	}
	emit("rebirth-requested", field{"group", tp.GroupID}, field{"edgeNode", tp.EdgeNodeID}, field{"reason", reason})
}

// asksRebirth reports whether the metrics of an NCMD set Node Control/Rebirth
// true.
func asksRebirth(metrics []*pb.Payload_Metric) bool {
	for _, m := range metrics {
		if m.GetName() == rebirthMetric && m.GetBooleanValue() {
			return true
		}
	}
	return false
}

// metricsSum identifies the metrics of a message: the tap and the handler
// each have their own decoding of the same payload.
func metricsSum(metrics []*pb.Payload_Metric) [sha256.Size]byte {
	b, err := proto.MarshalOptions{Deterministic: true}.Marshal(&pb.Payload{Metrics: metrics})
	if err != nil {
		return [sha256.Size]byte{}
	}
	return sha256.Sum256(b)
}

// arrived records a message of an edge node before the library handles it,
// on the transport's goroutine, so that its handler, which the library can
// call as soon as it has applied the message, finds it (stateOf).
func (h *hostRole) arrived(t string, data []byte) {
	tp, ok := nodeMessage(t)
	if !ok {
		return
	}
	var sum [sha256.Size]byte
	if tp.Type != topic.NDEATH && tp.Type != topic.DDEATH {
		p, err := payload.Decode(data)
		if err != nil {
			return
		}
		sum = metricsSum(p.GetMetrics())
	}
	key := tp.GroupID + "/" + tp.EdgeNodeID
	h.appliedMu.Lock()
	defer h.appliedMu.Unlock()
	q := append(h.applied[key], &applied{typ: tp.Type.String(), device: tp.DeviceID, sum: sum, done: make(chan struct{})})
	if len(q) > maxApplied {
		q = q[len(q)-maxApplied:]
	}
	h.applied[key] = q
	h.pending = q[len(q)-1]
}

// recordApplied sets the state of the edge node of the message arrived
// recorded last, once the library's handler has returned. The host sets no
// decision (AuthorizeNode, SessionChecksFor), so the library applies each
// message in its handler, in the order the messages arrive.
func (h *hostRole) recordApplied(t string, _ []byte) {
	tp, ok := nodeMessage(t)
	if !ok {
		return
	}
	h.appliedMu.Lock()
	a := h.pending
	h.pending = nil
	h.appliedMu.Unlock()
	if a == nil {
		return
	}
	a.node = h.app.GetNode(tp.GroupID, tp.EdgeNodeID)
	close(a.done)
}

// nodeMessage parses t, the topic of a message of an edge node or a device.
func nodeMessage(t string) (topic.Topic, bool) {
	tp, err := topic.Parse(t)
	if err != nil {
		return tp, false
	}
	switch tp.Type {
	case topic.NBIRTH, topic.NDATA, topic.NDEATH, topic.DBIRTH, topic.DDATA, topic.DDEATH:
		return tp, true
	}
	return tp, false
}

// stateOf returns the state of the edge node as the library left it when it
// had applied the message the handler is called for: the first message
// recorded for the edge node with the handler's type, device and metrics.
// The messages recorded before it were applied without a handler call and
// are discarded. Without one, or when the transport's goroutine has not
// recorded it within appliedWait, it returns the edge node's state now.
func (h *hostRole) stateOf(typ, group, node, device string, metrics []*pb.Payload_Metric) *host.EdgeNodeState {
	var sum [sha256.Size]byte
	if typ != "NDEATH" && typ != "DDEATH" {
		sum = metricsSum(metrics)
	}
	key := group + "/" + node
	var found *applied
	h.appliedMu.Lock()
	q := h.applied[key]
	for i, a := range q {
		if a.typ == typ && a.device == device && bytes.Equal(a.sum[:], sum[:]) {
			found = a
			if rest := q[i+1:]; len(rest) > 0 {
				h.applied[key] = rest
			} else {
				delete(h.applied, key)
			}
			break
		}
	}
	h.appliedMu.Unlock()
	if found != nil {
		select {
		case <-found.done:
			if found.node != nil {
				return found.node
			}
		case <-time.After(appliedWait):
		}
	}
	return h.app.GetNode(group, node)
}

// message writes the "message" event, with the seq, bdSeq, aliases and
// datatypes of the edge node as the library left them when it had applied
// the message (stateOf).
func (h *hostRole) message(typ, group, node, device string, metrics []*pb.Payload_Metric) {
	ns := h.stateOf(typ, group, node, device, metrics)
	var seq, bdSeq, dev any
	if ns != nil && typ != "NDEATH" {
		seq = ns.LastSeq
	}
	if device != "" {
		dev = device
	}
	if ns != nil && typ == "NDEATH" {
		bdSeq = ns.BdSeq
	}
	var (
		aliases map[uint64]string
		known   map[string]*pb.Payload_Metric
	)
	if ns != nil {
		aliases, known = ns.Aliases, ns.Metrics
		if ds := ns.Devices[device]; device != "" && ds != nil {
			aliases, known = ds.Aliases, ds.Metrics
		}
	}
	birth := typ == "NBIRTH" || typ == "DBIRTH"
	docs := []map[string]any{}
	h.mu.Lock()
	defer h.mu.Unlock()
	for _, m := range metrics {
		if typ == "NBIRTH" && m.GetName() == "bdSeq" {
			bdSeq = m.GetLongValue()
			if m.Datatype != nil {
				h.bdSeqs[group+"/"+node] = m.GetDatatype()
			}
			continue
		}
		name := m.GetName()
		if name == "" && m.Alias != nil {
			name = aliases[m.GetAlias()]
		}
		// A data metric without a datatype takes the one of its birth. The
		// library keeps the NBIRTH's bdSeq out of the node's metrics, so a bdSeq
		// in data (SparkplugNet adds it to every message) takes the datatype of
		// that bdSeq.
		if m.Datatype == nil {
			if known[name] != nil && known[name].Datatype != nil {
				m = withDatatypeOf(m, known[name].GetDatatype())
			} else if d, ok := h.bdSeqs[group+"/"+node]; ok && name == "bdSeq" && device == "" {
				m = withDatatypeOf(m, d)
			}
		}
		if birth {
			if t := m.GetTemplateValue(); t.GetIsDefinition() {
				for _, member := range t.GetMetrics() {
					h.members[name+"\x00"+member.GetName()] = datatypeName(member.GetDatatype())
				}
			}
		}
		doc := map[string]any{"name": nil, "datatype": nil, "value": nil}
		if name != "" {
			doc["name"] = name
		} else {
			doc["alias"] = m.GetAlias()
		}
		if m.Datatype != nil {
			doc["datatype"] = datatypeName(m.GetDatatype())
			v, err := jsonValue(m, h.members)
			if err != nil {
				diag("%s %s/%s/%s: metric %s: %v", typ, group, node, device, name, err)
			}
			doc["value"] = v
		}
		if props, err := jsonProperties(m); err != nil {
			diag("%s %s/%s/%s: metric %s: %v", typ, group, node, device, name, err)
		} else if props != nil {
			doc["properties"] = props
		}
		docs = append(docs, doc)
	}
	emit("message", field{"type", typ}, field{"group", group}, field{"edgeNode", node}, field{"device", dev},
		field{"seq", seq}, field{"bdSeq", bdSeq}, field{"metrics", docs})
}

func withDatatypeOf(m *pb.Payload_Metric, d uint32) *pb.Payload_Metric {
	c := cloneMetric(m)
	c.Datatype = &d
	return c
}

func (h *hostRole) nodeBirth(g, n string, ms []*pb.Payload_Metric) { h.message("NBIRTH", g, n, "", ms) }
func (h *hostRole) nodeData(g, n string, ms []*pb.Payload_Metric)  { h.message("NDATA", g, n, "", ms) }
func (h *hostRole) nodeDeath(g, n string)                          { h.message("NDEATH", g, n, "", nil) }
func (h *hostRole) deviceBirth(g, n, d string, ms []*pb.Payload_Metric) {
	h.message("DBIRTH", g, n, d, ms)
}
func (h *hostRole) deviceData(g, n, d string, ms []*pb.Payload_Metric) {
	h.message("DDATA", g, n, d, ms)
}
func (h *hostRole) deviceDeath(g, n, d string) { h.message("DDEATH", g, n, d, nil) }

// ---- operations ----

func target(p map[string]any) (group, node, device string, err error) {
	for _, k := range []string{"group", "edgeNode"} {
		v, ok := p[k].(string)
		if !ok || !idPattern.MatchString(v) {
			return "", "", "", invalid("%s is missing or invalid", k)
		}
	}
	group, node = p["group"].(string), p["edgeNode"].(string)
	if v, present := p["device"]; present && v != nil {
		s, ok := v.(string)
		if !ok || !idPattern.MatchString(s) {
			return "", "", "", invalid("device is invalid")
		}
		device = s
	}
	return group, node, device, nil
}

func (h *hostRole) sendCommand(p map[string]any) (any, error) {
	group, node, device, err := target(p)
	if err != nil {
		return nil, err
	}
	list, ok := p["metrics"].([]any)
	if !ok || len(list) == 0 {
		return nil, invalid("metrics is missing or empty")
	}
	metrics := make([]*pb.Payload_Metric, 0, len(list))
	for _, item := range list {
		m, _ := item.(map[string]any)
		name, nameOK := m["name"].(string)
		dt, dtOK := m["datatype"].(string)
		value, valueOK := m["value"]
		if !nameOK || name == "" || !dtOK || !valueOK {
			return nil, invalid("invalid metric %v", item)
		}
		pm, err := newMetric(name, nil, dt, value)
		if err != nil {
			return nil, invalid("metric %s: %v", name, err)
		}
		metrics = append(metrics, pm)
	}
	ctx, cancel := context.WithTimeout(forCall(context.Background()), opTimeout)
	defer cancel()
	if device != "" {
		if err := h.app.SendDeviceCommand(ctx, group, node, device, metrics); err != nil {
			return nil, notConnected(err)
		}
		return map[string]any{"published": []string{"DCMD/" + device}}, nil
	}
	if err := h.app.SendNodeCommand(ctx, group, node, metrics); err != nil {
		return nil, notConnected(err)
	}
	return map[string]any{"published": []string{"NCMD"}}, nil
}

func (h *hostRole) requestRebirth(p map[string]any) (any, error) {
	group, node, _, err := target(map[string]any{"group": p["group"], "edgeNode": p["edgeNode"]})
	if err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(forCall(context.Background()), opTimeout)
	defer cancel()
	if err := h.app.RequestRebirth(ctx, group, node); err != nil {
		return nil, notConnected(err)
	}
	return map[string]any{"published": []string{"NCMD"}}, nil
}

func (h *hostRole) nodes(map[string]any) (any, error) {
	all := h.app.Nodes()
	sort.Slice(all, func(i, j int) bool {
		if all[i].GroupID != all[j].GroupID {
			return all[i].GroupID < all[j].GroupID
		}
		return all[i].EdgeNodeID < all[j].EdgeNodeID
	})
	nodes := []map[string]any{}
	for _, n := range all {
		ids := make([]string, 0, len(n.Devices))
		for id := range n.Devices {
			ids = append(ids, id)
		}
		sort.Strings(ids)
		devices := []map[string]any{}
		for _, id := range ids {
			devices = append(devices, map[string]any{"device": id, "online": n.Devices[id].Online})
		}
		nodes = append(nodes, map[string]any{"group": n.GroupID, "edgeNode": n.EdgeNodeID, "online": n.Online,
			"bdSeq": n.BdSeq, "devices": devices})
	}
	return map[string]any{"nodes": nodes}, nil
}
