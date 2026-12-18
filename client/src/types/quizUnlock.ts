export type TQuizUnlockData = {
  locked: boolean;
  priceSats: number;
  paymentRequest?: string;
  expiresAt?: string;
};

export type TQuizUnlock = {
  status: string;
  data: TQuizUnlockData;
};

export type TQuizEarningByQuiz = {
  quizID: string;
  quizTitle: string;
  unlockCount: number;
  totalSats: number;
};

export type TQuizEarning = {
  quizID: string;
  quizTitle: string;
  studentName: string;
  amountSats: number;
  paidAt: string;
};

export type TQuizEarnings = {
  status: string;
  data: {
    priceSats: number;
    walletAddress: string;
    totalSats: number;
    unlockCount: number;
    byQuiz: TQuizEarningByQuiz[];
    recent: TQuizEarning[];
  };
};
