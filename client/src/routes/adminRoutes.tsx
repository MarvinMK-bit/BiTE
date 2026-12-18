import React, { Fragment } from "react";
import { Routes } from "react-router-dom";
import {
  Bitcoin,
  Eye,
  FileQuestion,
  LayoutDashboard,
  Settings,
  Trophy,
  Users,
  XCircle,
} from "lucide-react";

import type { TRoute } from "../types/routes";
import { renderRoutes } from "./renderRoutes";
import { DashboardLayout } from "../components/layout/Dashboard";
import { PageNotFound } from "../components/pages/common/PageNotFound";
import { AdminQuizView } from "../components/pages/quiz/AdminQuizView";
import { AdminQuizUpdate } from "../components/pages/quiz/AdminQuizUpdate";
import { AdminQuizAttemptUpdate } from "../components/pages/quiz/AdminQuizAttemptUpdate";
import { AdminPostQuiz } from "../components/pages/quiz/AdminPostQuiz";
import { AdminPostQuestion } from "../components/pages/question/AdminPostQuestion";
import { AdminViewQuestions } from "../components/pages/question/AdminViewQuestions";
import { AdminUpdateQuestion } from "../components/pages/question/AdminUpdateQuestion";
import { AdminDashboard } from "../components/pages/quiz/AdminDashboard";
import { AdminDeleteQuiz } from "../components/pages/quiz/AdminDeleteQuiz";
import { AdminDeleteQuestion } from "../components/pages/question/AdminDeleteQuestion";
import { AdminDuplicateQuiz } from "../components/pages/quiz/AdminDuplicateQuiz";
import { AdminShowQuiz } from "../components/pages/quiz/AdminShowQuiz";
import { AdminHideQuiz } from "../components/pages/quiz/AdminHideQuiz";
import { AdminRankingView } from "../components/pages/ranking/AdminRankingView";
import { AdminSiteVisitView } from "../components/pages/siteVisit/AdminSiteVisitView";
import { AdminUserView } from "../components/pages/user/AdminUserView";
import { AdminSatsRewardsPage } from "../components/pages/satsreward/AdminSatsRewardsPage";
import { SettingsPage } from "../components/pages/user/SettingsPage";
import { AdminEarningsPage } from "../components/pages/earnings/AdminEarningsPage";
import { useAuthStore } from "../stores/auth";

// Site-wide admin pages that limited (paywall) admins don't get.
const FULL_ADMIN_ONLY_PATHS = [
  "/a/users",
  "/a/rankings",
  "/a/site-visits",
  "/a/rewards",
];

export const AdminRoutes: React.FC = () => {
  const isLimitedAdmin = useAuthStore(
    (state) => !!state.auth.user?.isLimitedAdmin,
  );

  const allRoutes: TRoute = {
    title: "Admin",
    pages: [
      {
        title: "Dashboard",
        icon: <LayoutDashboard className="h-4 w-4" />,
        path: "/a/dashboard",
        showInSidebar: true,
        // Limited admins see their quizzes instead of site-wide stats.
        element: isLimitedAdmin ? <AdminQuizView /> : <AdminDashboard />,
      },
      {
        title: "Quizzes",
        icon: <FileQuestion className="h-4 w-4" />,
        path: "/a/quizzes",
        showInSidebar: true,
        element: <AdminQuizView />,
      },
      {
        title: "Users",
        icon: <Users className="h-4 w-4" />,
        path: "/a/users",
        showInSidebar: true,
        element: <AdminUserView />,
      },
      {
        title: "Rankings",
        icon: <Trophy className="h-4 w-4" />,
        path: "/a/rankings",
        showInSidebar: true,
        element: <AdminRankingView />,
      },
      {
        title: "Site Visits",
        icon: <Eye className="h-4 w-4" />,
        path: "/a/site-visits",
        showInSidebar: true,
        element: <AdminSiteVisitView />,
      },
      {
        title: "Rewards",
        icon: <Bitcoin className="h-4 w-4" />,
        path: "/a/rewards",
        showInSidebar: true,
        element: <AdminSatsRewardsPage />,
      },
      {
        title: "New Quiz",
        icon: <FileQuestion className="h-4 w-4" />,
        path: "/a/quizzes/new",
        showInSidebar: false,
        element: <AdminPostQuiz />,
      },
      {
        title: "Edit Quiz",
        icon: <FileQuestion className="h-4 w-4" />,
        path: "/a/quizzes/:quizID/edit",
        showInSidebar: false,
        element: <AdminQuizUpdate />,
      },
      {
        title: "Quiz Attemptability",
        icon: <FileQuestion className="h-4 w-4" />,
        path: "/a/quizzes/:quizID/attempt",
        showInSidebar: false,
        element: <AdminQuizAttemptUpdate />,
      },
      {
        title: "Show Quiz",
        icon: <FileQuestion className="h-4 w-4" />,
        path: "/a/quizzes/:quizID/show",
        showInSidebar: false,
        element: <AdminShowQuiz />,
      },
      {
        title: "Hide Quiz",
        icon: <FileQuestion className="h-4 w-4" />,
        path: "/a/quizzes/:quizID/hide",
        showInSidebar: false,
        element: <AdminHideQuiz />,
      },
      {
        title: "Questions",
        icon: <FileQuestion className="h-4 w-4" />,
        path: "/a/quizzes/:quizID/questions",
        showInSidebar: false,
        element: <AdminViewQuestions />,
      },
      {
        title: "New Question",
        icon: <FileQuestion className="h-4 w-4" />,
        path: "/a/quizzes/:quizID/questions/new",
        showInSidebar: false,
        element: <AdminPostQuestion />,
      },
      {
        title: "Edit Question",
        icon: <FileQuestion className="h-4 w-4" />,
        path: "/a/quizzes/:quizID/questions/:questionID/edit",
        showInSidebar: false,
        element: <AdminUpdateQuestion />,
      },
      {
        title: "Delete Question",
        icon: <FileQuestion className="h-4 w-4" />,
        path: "/a/quizzes/:quizID/questions/:questionID/delete",
        showInSidebar: false,
        element: <AdminDeleteQuestion />,
      },
      {
        title: "Delete Quiz",
        icon: <FileQuestion className="h-4 w-4" />,
        path: "/a/quizzes/:quizID/delete",
        showInSidebar: false,
        element: <AdminDeleteQuiz />,
      },
      {
        title: "Duplicate Quiz",
        icon: <FileQuestion className="h-4 w-4" />,
        path: "/a/quizzes/:quizID/duplicate",
        showInSidebar: false,
        element: <AdminDuplicateQuiz />,
      },
      {
        title: "Settings",
        icon: <Settings className="h-4 w-4" />,
        path: "/a/settings",
        showInSidebar: true,
        element: <SettingsPage />,
      },

      // Page Not Found - Wildcard Route
      {
        title: "Page Not Found",
        icon: <XCircle className="h-4 w-4" />,
        path: "/*",
        showInSidebar: false,
        element: <PageNotFound />,
      },
    ],
  };
  // Limited admins get an Earnings page (shown just before Settings) and lose
  // the site-wide pages.
  const earningsPage = {
    title: "Earnings",
    icon: <Bitcoin className="h-4 w-4" />,
    path: "/a/earnings",
    showInSidebar: true,
    element: <AdminEarningsPage />,
  };
  const limitedPages = allRoutes.pages.filter(
    (page) => !FULL_ADMIN_ONLY_PATHS.includes(page.path),
  );
  const settingsIndex = limitedPages.findIndex(
    (page) => page.path === "/a/settings",
  );
  limitedPages.splice(
    settingsIndex >= 0 ? settingsIndex : limitedPages.length,
    0,
    earningsPage,
  );

  const routes: TRoute = isLimitedAdmin
    ? { ...allRoutes, pages: limitedPages }
    : allRoutes;

  return (
    <Fragment>
      <DashboardLayout routes={routes}>
        <Routes>{renderRoutes(routes.pages)}</Routes>
      </DashboardLayout>
    </Fragment>
  );
};
