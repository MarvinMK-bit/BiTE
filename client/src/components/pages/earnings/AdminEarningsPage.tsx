import React from "react";
import { useQuery } from "@tanstack/react-query";
import { Bitcoin, Wallet } from "lucide-react";
import { quizUnlockAPI } from "../../../api/quizUnlock";
import { AlertCard } from "../../ui/shared/AlertCard";
import { Skeleton } from "../../ui/shared/Skeleton";

const formatDate = (iso: string) =>
  new Date(iso).toLocaleString(undefined, {
    day: "numeric",
    month: "short",
    year: "numeric",
    hour: "2-digit",
    minute: "2-digit",
  });

export const AdminEarningsPage: React.FC = () => {
  const { data, isPending, isError, error } = useQuery({
    queryKey: ["myQuizEarnings"],
    queryFn: () => quizUnlockAPI.getMyEarnings(),
  });

  const earnings = data?.data;

  return (
    <div className="w-full h-full py-6 space-y-8">
      <div className="flex items-center gap-4">
        <div className="p-3 bg-slate-900 rounded-2xl text-white">
          <Bitcoin size={32} />
        </div>
        <div>
          <h1 className="text-2xl font-bold text-slate-900 tracking-tight">
            Earnings
          </h1>
          <p className="text-sm text-gray-500">
            Sats paid by students to unlock your quizzes. They go straight to
            your Blink wallet.
          </p>
        </div>
      </div>

      {isError && (
        <AlertCard
          type="error"
          message={error?.message || "Couldn't load your earnings."}
        />
      )}

      {isPending && (
        <div className="grid grid-cols-1 sm:grid-cols-3 gap-4">
          {Array.from({ length: 3 }).map((_, i) => (
            <Skeleton key={i} className="h-24 w-full rounded-2xl" />
          ))}
        </div>
      )}

      {earnings && (
        <>
          <div className="grid grid-cols-1 sm:grid-cols-3 gap-4">
            <div className="p-5 rounded-2xl border border-gray-200 bg-white">
              <p className="text-sm text-gray-500">Total earned</p>
              <p className="text-2xl font-bold text-slate-900">
                {earnings.totalSats.toLocaleString()} sats
              </p>
            </div>
            <div className="p-5 rounded-2xl border border-gray-200 bg-white">
              <p className="text-sm text-gray-500">Quiz unlocks</p>
              <p className="text-2xl font-bold text-slate-900">
                {earnings.unlockCount.toLocaleString()}
              </p>
            </div>
            <div className="p-5 rounded-2xl border border-gray-200 bg-white">
              <p className="text-sm text-gray-500">Price per quiz</p>
              <p className="text-2xl font-bold text-slate-900">
                {earnings.priceSats} sats
              </p>
            </div>
          </div>

          <div className="flex items-center gap-2 text-sm text-gray-600">
            <Wallet className="w-4 h-4" />
            {earnings.walletAddress ? (
              <span>
                Payments go to <strong>{earnings.walletAddress}</strong>
              </span>
            ) : (
              <span className="text-red-500">
                No verified Blink wallet: students can't unlock your quizzes
                until one is added.
              </span>
            )}
          </div>

          <div className="space-y-3">
            <h2 className="text-lg font-semibold text-slate-900">By quiz</h2>
            {earnings.byQuiz.length === 0 ? (
              <p className="text-sm text-gray-500">
                No quiz has been unlocked yet.
              </p>
            ) : (
              <div className="rounded-2xl border border-gray-200 bg-white divide-y divide-gray-100">
                {earnings.byQuiz.map((q) => (
                  <div
                    key={q.quizID}
                    className="flex items-center justify-between gap-4 p-4"
                  >
                    <span className="text-slate-800">{q.quizTitle}</span>
                    <span className="text-sm text-gray-500 whitespace-nowrap">
                      {q.unlockCount} unlocks ·{" "}
                      <strong className="text-slate-900">
                        {q.totalSats.toLocaleString()} sats
                      </strong>
                    </span>
                  </div>
                ))}
              </div>
            )}
          </div>

          {earnings.recent.length > 0 && (
            <div className="space-y-3">
              <h2 className="text-lg font-semibold text-slate-900">
                Recent unlocks
              </h2>
              <div className="rounded-2xl border border-gray-200 bg-white divide-y divide-gray-100">
                {earnings.recent.map((r, i) => (
                  <div
                    key={`${r.quizID}-${r.paidAt}-${i}`}
                    className="flex items-center justify-between gap-4 p-4"
                  >
                    <div>
                      <p className="text-slate-800">{r.studentName}</p>
                      <p className="text-xs text-gray-500">
                        {r.quizTitle} · {formatDate(r.paidAt)}
                      </p>
                    </div>
                    <span className="text-sm font-semibold text-green-600 whitespace-nowrap">
                      +{r.amountSats} sats
                    </span>
                  </div>
                ))}
              </div>
            </div>
          )}
        </>
      )}
    </div>
  );
};
