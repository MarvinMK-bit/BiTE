import React from "react";
import { useMutation, useQuery } from "@tanstack/react-query";
import { QRCodeSVG } from "qrcode.react";
import { Zap, Copy, Check, Lock } from "lucide-react";
import { quizUnlockAPI } from "../../../api/quizUnlock";
import type { TQuizUnlockData } from "../../../types/quizUnlock";
import { Button } from "../shared/Btn";

interface QuizUnlockPanelProps {
  quizID: string;
  unlock: TQuizUnlockData;
  onUnlocked: () => void;
}

export const QuizUnlockPanel: React.FC<QuizUnlockPanelProps> = (props) => {
  const [invoice, setInvoice] = React.useState<string | undefined>(
    props.unlock.paymentRequest,
  );
  const [copied, setCopied] = React.useState(false);

  const createInvoice = useMutation({
    mutationFn: () => quizUnlockAPI.createInvoice({ quizID: props.quizID }),
    onSuccess: (res) => {
      if (!res.data.locked) {
        props.onUnlocked();
        return;
      }
      setInvoice(res.data.paymentRequest);
    },
  });

  // While an invoice is showing, ask the server every 3 seconds if it's paid.
  const { data: status } = useQuery({
    queryKey: ["quizUnlockPoll", props.quizID, invoice],
    queryFn: () => quizUnlockAPI.getStatus({ quizID: props.quizID }),
    enabled: !!invoice,
    refetchInterval: 3000,
  });

  const { onUnlocked } = props;
  React.useEffect(() => {
    if (!status) return;
    if (!status.data.locked) {
      onUnlocked();
    } else if (!status.data.paymentRequest) {
      // The invoice expired: let the user ask for a new one.
      setInvoice(undefined);
    }
  }, [status, onUnlocked]);

  const copyInvoice = async () => {
    if (!invoice) return;
    try {
      await navigator.clipboard.writeText(invoice);
      setCopied(true);
      setTimeout(() => setCopied(false), 2000);
    } catch {
      setCopied(false);
    }
  };

  return (
    <div className="w-full max-w-md mx-auto px-4 py-8">
      <div
        className="w-full flex flex-col items-center gap-5 border border-gray-200
        shadow-sm p-6 sm:p-8 rounded-2xl bg-white text-center"
      >
        <div className="w-12 h-12 rounded-full bg-orange-100 flex items-center justify-center">
          <Lock className="w-6 h-6 text-orange-500" />
        </div>
        <div className="space-y-1">
          <h2 className="text-lg font-semibold text-gray-800">
            This quiz is locked
          </h2>
          <p className="text-sm text-gray-500">
            Pay {props.unlock.priceSats} sats once to unlock it for good. The
            sats go straight to the quiz's creator.
          </p>
        </div>

        {!invoice && (
          <Button
            type="button"
            className="w-full gap-2"
            onClick={() => createInvoice.mutate()}
            disabled={createInvoice.isPending}
          >
            <Zap className="w-4 h-4" />
            {createInvoice.isPending
              ? "Creating invoice..."
              : `Unlock for ${props.unlock.priceSats} sats`}
          </Button>
        )}

        {createInvoice.isError && (
          <p className="text-sm text-red-500">
            {createInvoice.error?.message || "Couldn't create the invoice."}
          </p>
        )}

        {invoice && (
          <div className="w-full flex flex-col items-center gap-4">
            <a
              href={`lightning:${invoice}`}
              className="p-3 bg-white border border-gray-200 rounded-xl"
              title="Open in your Lightning wallet"
            >
              <QRCodeSVG value={invoice.toUpperCase()} size={220} />
            </a>
            <p className="text-xs text-gray-500">
              Scan with any Lightning wallet, or tap the code on your phone.
            </p>
            <div className="w-full flex gap-2">
              <a
                href={`lightning:${invoice}`}
                className="flex-1 flex items-center justify-center gap-2 h-10 rounded-md
                bg-(--clr-primary) text-gray-200 text-sm"
              >
                <Zap className="w-4 h-4" />
                Open wallet
              </a>
              <button
                type="button"
                onClick={copyInvoice}
                className="flex-1 flex items-center justify-center gap-2 h-10 rounded-md
                border border-gray-300 text-gray-700 text-sm cursor-pointer"
              >
                {copied ? (
                  <Check className="w-4 h-4" />
                ) : (
                  <Copy className="w-4 h-4" />
                )}
                {copied ? "Copied" : "Copy invoice"}
              </button>
            </div>
            <p className="text-xs text-gray-400 animate-pulse">
              Waiting for payment...
            </p>
          </div>
        )}
      </div>
    </div>
  );
};
