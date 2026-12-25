import { useState, useEffect } from "react";
import { Link } from "react-router-dom";
import { Calendar, Loader2, QrCode, XCircle } from "lucide-react";
import api from "../api";

export default function DashboardPage({ user }) {
  const [records, setRecords] = useState([]);
  const [loading, setLoading] = useState(true);
  const [reschedId, setReschedId] = useState(null);
  const [newDate, setNewDate] = useState("2027-02-20");
  const [newSlot, setNewSlot] = useState("11:30 AM");
  const [msg, setMsg] = useState("");

  const load = () => {
    if (!user) { setLoading(false); return; }
    setLoading(true);
    api.get("/registrations/my").then((r) => setRecords(r.data?.data || [])).catch(() => setRecords([])).finally(() => setLoading(false));
  };
  useEffect(() => { load(); }, [user]);

  const handleCancel = async (id) => {
    try {
      await api.put(`/registrations/${id}/cancel`);
      setMsg("Appointment cancelled and slot released.");
      load();
    } catch (err) {
      setMsg(err.response?.data?.error || "Could not cancel");
    }
  };

  const handleReschedule = async (id) => {
    try {
      await api.put(`/registrations/${id}/reschedule`, { appointmentDate: newDate, slotTime: newSlot });
      setReschedId(null);
      setMsg("Appointment rescheduled successfully.");
      load();
    } catch (err) {
      setMsg(err.response?.data?.error || "Could not reschedule");
    }
  };

  if (!user) return (
    <div className="mx-auto max-w-3xl px-4 py-16 text-center space-y-4">
      <h1 className="text-2xl font-bold text-white">Sign in to view your Clinic Passes</h1>
      <Link to="/login" className="inline-block rounded-sm px-5 py-2.5 text-sm font-semibold text-white" style={{ backgroundColor: "#0891b2" }}>Go to Sign In</Link>
    </div>
  );

  return (
    <div className="mx-auto max-w-5xl px-4 py-8 space-y-8">
      <div className="flex flex-wrap items-center justify-between gap-2">
        <div><h1 className="text-2xl font-bold text-white">My Appointments &amp; Confirmation Passes</h1><p className="text-sm text-slate-400">{user.name} · {user.userCode}</p></div>
        <Link to="/" className="text-sm underline text-slate-300">Browse Clinics</Link>
      </div>
      {msg && <div className="rounded-sm border border-emerald-500/30 bg-emerald-500/10 p-3 text-sm text-emerald-300">{msg}</div>}
      {loading ? <div className="py-12 text-center"><Loader2 className="mx-auto h-6 w-6 animate-spin" /></div> : records.length === 0 ? (
        <div className="rounded-md border border-slate-800 bg-slate-900/40 p-10 text-center text-slate-400">No appointments booked yet.</div>
      ) : (
        <div className="space-y-4">
          {records.map((rec) => (
            <div key={rec._id} className="rounded-md border border-slate-800 bg-slate-900/60 p-5 space-y-3">
              <div className="flex flex-wrap items-center justify-between gap-3">
                <div className="flex items-start gap-3">
                  <div className="rounded-sm border border-cyan-500/30 bg-cyan-950/40 p-2.5 text-cyan-300"><QrCode className="h-6 w-6" /></div>
                  <div>
                    <span className="font-mono text-xs text-cyan-300">PASS {rec.referenceCode}</span>
                    <h3 className="text-base font-semibold text-white">{rec.targetTitle}</h3>
                    <p className="text-xs text-slate-400 flex items-center gap-1.5 mt-0.5"><Calendar className="h-3.5 w-3.5" /> {rec.appointmentDate || "2027-02-15"} · {rec.slotTime || "09:30 AM"} · ${Number(rec.totalPrice).toFixed(2)}</p>
                  </div>
                </div>
                <div className="flex items-center gap-2">
                  <span className="rounded-sm bg-slate-800 px-2.5 py-1 text-xs font-medium capitalize text-slate-200">{rec.status}</span>
                  {rec.status !== "cancelled" && rec.status !== "completed" && (
                    <>
                      <button type="button" onClick={() => setReschedId(reschedId === rec._id ? null : rec._id)} className="rounded-sm border border-cyan-500/40 px-2.5 py-1 text-xs text-cyan-300">Reschedule</button>
                      <button type="button" onClick={() => handleCancel(rec._id)} className="inline-flex items-center gap-1 rounded-sm border border-red-500/40 px-2.5 py-1 text-xs text-red-300"><XCircle className="h-3.5 w-3.5" /> Cancel</button>
                    </>
                  )}
                </div>
              </div>
              {reschedId === rec._id && (
                <div className="flex flex-wrap gap-2 border-t border-slate-800 pt-3">
                  <input type="date" value={newDate} onChange={(e) => setNewDate(e.target.value)} className="rounded-sm border border-slate-700 bg-slate-950 px-2.5 py-1 text-xs text-white" />
                  <select value={newSlot} onChange={(e) => setNewSlot(e.target.value)} className="rounded-sm border border-slate-700 bg-slate-950 px-2.5 py-1 text-xs text-white">
                    <option>09:30 AM</option><option>11:30 AM</option><option>04:00 PM</option>
                  </select>
                  <button type="button" onClick={() => handleReschedule(rec._id)} className="rounded-sm px-3 py-1 text-xs font-semibold text-white" style={{ backgroundColor: "#0891b2" }}>Save Slot</button>
                </div>
              )}
            </div>
          ))}
        </div>
      )}
    </div>
  );
}