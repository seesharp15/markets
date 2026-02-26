import React, { useEffect, useMemo, useState } from 'react';
import ReactFlow, { Background, Controls, MiniMap, addEdge, useEdgesState, useNodesState } from 'reactflow';
import 'reactflow/dist/style.css';
import { DateTime } from 'luxon';

const defaultNodes = [
  { id: 'src', position: { x: 0, y: 0 }, data: { label: 'Trades (BTC-USD)' }, type: 'input' },
  { id: 'sma', position: { x: 220, y: -40 }, data: { label: 'EMA(50)' } },
  { id: 'cond', position: { x: 440, y: 0 }, data: { label: 'Crosses Above' } },
  { id: 'act', position: { x: 660, y: 0 }, data: { label: 'Submit Buy' }, type: 'output' },
];
const defaultEdges = [
  { id: 'e1', source: 'src', target: 'sma' },
  { id: 'e2', source: 'sma', target: 'cond' },
  { id: 'e3', source: 'cond', target: 'act' },
];

type PnLPoint = { ts: number; equity: number; unreal: number; realized: number };

type StreamEvent = {
  trade?: { symbol: string; price: number; size: number; side: string; ts: { process_ts_ms: number } };
  ob?: { symbol: string; bids: { price: number; size: number }[]; asks: { price: number; size: number }[]; ts: { process_ts_ms: number } };
};

const wsBase =
  (import.meta as any).env?.VITE_API_WS ||
  // dev convenience: if on Vite (5173), default to backend 8080; otherwise same host
  (location.port === '5173'
    ? `${location.protocol === 'https:' ? 'wss' : 'ws'}://localhost:8080`
    : `${location.protocol === 'https:' ? 'wss' : 'ws'}://${location.host}`);
const wsUrl = (subject: string) => `${wsBase}/ws/stream?subject=${encodeURIComponent(subject)}`;

function useStream(subject: string) {
  const [events, setEvents] = useState<StreamEvent[]>([]);
  useEffect(() => {
    const ws = new WebSocket(wsUrl(subject));
    ws.onmessage = (m) => {
      try {
        const parsed = JSON.parse(m.data);
        setEvents((prev) => [...prev.slice(-200), parsed]);
      } catch (e) {
        console.error(e);
      }
    };
    return () => ws.close();
  }, [subject]);
  return events;
}

const Stat = ({ label, value, sub }: { label: string; value: string; sub?: string }) => (
  <div className="card p-4 flex flex-col gap-1">
    <div className="text-slate-400 text-xs uppercase tracking-wide">{label}</div>
    <div className="text-2xl font-semibold">{value}</div>
    {sub && <div className="text-xs text-slate-500">{sub}</div>}
  </div>
);

export default function App() {
  const trades = useStream('md.coinbase.BTC-USD.trades');
  const book = useStream('md.coinbase.BTC-USD.l2');

  const [nodes, setNodes, onNodesChange] = useNodesState(defaultNodes);
  const [edges, setEdges, onEdgesChange] = useEdgesState(defaultEdges);

  const addAction = () => {
    const id = `act-${Date.now()}`;
    setNodes((nds) => [...nds, { id, position: { x: 660, y: 120 }, data: { label: 'Close Position' }, type: 'output' }]);
    setEdges((eds) => addEdge({ id: `e-${id}`, source: 'cond', target: id }, eds));
  };

  const latestTrade = [...trades].reverse().find((e) => e.trade)?.trade;
  const bestBid = [...book].reverse().find((e) => e.ob)?.ob?.bids?.[0];
  const bestAsk = [...book].reverse().find((e) => e.ob)?.ob?.asks?.[0];

  const pnl: PnLPoint = useMemo(() => ({
    ts: Date.now(),
    equity: 100000 + Math.random() * 2000 - 1000,
    unreal: Math.random() * 500 - 250,
    realized: 1200,
  }), [trades.length]);

  return (
    <div className="min-h-screen bg-[#0b0f19] text-slate-100">
      <header className="px-10 py-6 flex items-center justify-between sticky top-0 bg-[#0b0f19]/80 backdrop-blur">
        <div>
          <div className="text-sm text-slate-400">Deterministic Trading Runtime</div>
          <div className="text-2xl font-semibold">Markets Control Plane</div>
        </div>
        <button onClick={addAction} className="px-3 py-2 rounded-lg bg-brand text-white font-medium shadow">
          + Add Action Node
        </button>
      </header>

      <main className="px-10 pb-16 grid grid-cols-12 gap-6">
        <section className="col-span-8 card p-4">
          <div className="flex items-center justify-between mb-3">
            <div className="font-semibold">Strategy Builder</div>
            <div className="text-xs text-slate-400">Drag to wire conditions</div>
          </div>
          <div className="h-[480px] rounded-xl overflow-hidden bg-[#0f172a] border border-white/5">
            <ReactFlow
              nodes={nodes}
              edges={edges}
              onNodesChange={onNodesChange}
              onEdgesChange={onEdgesChange}
              onConnect={(params) => setEdges((eds) => addEdge(params, eds))}
              fitView
              style={{ background: '#0f172a' }}
            >
              <Background color="#1f2937" gap={16} />
              <MiniMap />
              <Controls />
            </ReactFlow>
          </div>
        </section>

        <section className="col-span-4 flex flex-col gap-4">
          <Stat label="Equity" value={`$${pnl.equity.toFixed(2)}`} sub={`Unrealized ${pnl.unreal.toFixed(2)}, Realized ${pnl.realized.toFixed(2)}`} />
          <Stat label="Best Bid/Ask" value={bestBid && bestAsk ? `${bestBid.price} / ${bestAsk.price}` : '—'} sub="BTC-USD" />
          <div className="card p-4">
            <div className="text-sm text-slate-300 mb-2">Latest Trade</div>
            {latestTrade ? (
              <div className="flex items-center justify-between">
                <div>
                  <div className="text-lg font-semibold">{latestTrade.price.toFixed(2)}</div>
                  <div className="text-xs text-slate-400">Size {latestTrade.size}</div>
                </div>
                <div className="text-xs text-slate-500">{DateTime.fromMillis(latestTrade.ts.process_ts_ms ?? Date.now()).toFormat('HH:mm:ss')}</div>
              </div>
            ) : (
              <div className="text-slate-500 text-sm">Waiting for stream…</div>
            )}
          </div>
          <div className="card p-4">
            <div className="text-sm text-slate-300 mb-2">Controls</div>
            <div className="grid grid-cols-2 gap-3">
              <button className="rounded-lg bg-brand/80 hover:bg-brand px-3 py-2">Start</button>
              <button className="rounded-lg bg-slate-700 hover:bg-slate-600 px-3 py-2">Pause</button>
              <button className="rounded-lg bg-red-600/80 hover:bg-red-600 px-3 py-2 col-span-2">Kill Switch</button>
            </div>
          </div>
        </section>

        <section className="col-span-12 grid grid-cols-3 gap-4">
          <div className="card p-4">
            <div className="text-sm text-slate-300 mb-2">Live Feed (trades)</div>
            <div className="h-56 overflow-auto space-y-2 text-sm text-slate-300">
              {trades.slice(-30).reverse().map((e, idx) => (
                <div key={idx} className="flex justify-between border-b border-white/5 pb-1">
                  <span>{e.trade?.side?.toUpperCase()} {e.trade?.size}</span>
                  <span className="font-mono">{e.trade?.price.toFixed(2)}</span>
                </div>
              ))}
            </div>
          </div>
          <div className="card p-4">
            <div className="text-sm text-slate-300 mb-2">Order Book (top 5)</div>
            <div className="grid grid-cols-2 gap-2 text-sm">
              <div>
                <div className="text-xs text-slate-500 mb-1">Bids</div>
                {bestBid ? (
                  <div>{bestBid.price.toFixed(2)} <span className="text-slate-500">({bestBid.size})</span></div>
                ) : <div className="text-slate-500">—</div>}
              </div>
              <div>
                <div className="text-xs text-slate-500 mb-1">Asks</div>
                {bestAsk ? (
                  <div>{bestAsk.price.toFixed(2)} <span className="text-slate-500">({bestAsk.size})</span></div>
                ) : <div className="text-slate-500">—</div>}
              </div>
            </div>
          </div>
          <div className="card p-4">
            <div className="text-sm text-slate-300 mb-2">Status</div>
            <div className="flex items-center gap-2 text-green-400">
              <span className="h-2 w-2 rounded-full bg-green-400 animate-pulse"></span>
              Connected to NATS
            </div>
          </div>
        </section>
      </main>
    </div>
  );
}
