import { SERVER_URL } from "../constants/urls";
import type { TQuizEarnings, TQuizUnlock } from "../types/quizUnlock";

class QuizUnlockAPI {
  // Is this quiz locked for me? Also confirms a payment once it lands.
  getStatus = async ({ quizID }: { quizID: string }): Promise<TQuizUnlock> => {
    const response = await fetch(`${SERVER_URL}/quiz/${quizID}/unlock`, {
      method: "GET",
      headers: {
        "Content-type": "application/json",
      },
    });

    if (!response.ok) {
      const error = await response.json();
      throw new Error(error.message);
    }
    return await response.json();
  };

  // Get a Lightning invoice that pays the quiz creator directly.
  createInvoice = async ({
    quizID,
  }: {
    quizID: string;
  }): Promise<TQuizUnlock> => {
    const response = await fetch(`${SERVER_URL}/quiz/${quizID}/unlock`, {
      method: "POST",
      headers: {
        "Content-type": "application/json",
      },
    });

    if (!response.ok) {
      const error = await response.json();
      throw new Error(error.message);
    }
    return await response.json();
  };

  // What my paid quizzes have earned (for quiz creators).
  getMyEarnings = async (): Promise<TQuizEarnings> => {
    const response = await fetch(`${SERVER_URL}/quizunlock/earnings`, {
      method: "GET",
      headers: {
        "Content-type": "application/json",
      },
    });

    if (!response.ok) {
      const error = await response.json();
      throw new Error(error.message);
    }
    return await response.json();
  };
}

export const quizUnlockAPI = new QuizUnlockAPI();
