import { lazy, Suspense } from "react";
import { BrowserRouter, Navigate, Route, Routes } from "react-router-dom";
import { ClickBurst } from "./components/ClickBurst";
import { CursorGlow } from "./components/CursorGlow";
import { LenisProvider } from "./components/LenisProvider";
import { Home } from "./pages/Home";

const SceneBackdrop = lazy(() =>
  import("./components/SceneBackdrop").then((m) => ({
    default: m.SceneBackdrop,
  })),
);

export default function App() {
  return (
    <BrowserRouter>
      <LenisProvider>
        <Suspense fallback={null}>
          <SceneBackdrop />
        </Suspense>
        <CursorGlow />
        <ClickBurst />
        <Routes>
          <Route path="/" element={<Home />} />
          <Route path="*" element={<Navigate to="/" replace />} />
        </Routes>
      </LenisProvider>
    </BrowserRouter>
  );
}
