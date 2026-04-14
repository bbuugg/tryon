import "@xyflow/react/dist/style.css";
import { StrictMode } from "react";
import { createRoot } from "react-dom/client";
import "react-photo-view/dist/react-photo-view.css";
import { RouterProvider } from "react-router";
import { SessionProvider } from "./features/auth/store/session-store.tsx";
import "./index.css";
import router from "./router.tsx";

createRoot(document.getElementById("root")!).render(
  <StrictMode>
    <SessionProvider>
      <RouterProvider router={router} />
    </SessionProvider>
  </StrictMode>,
);
