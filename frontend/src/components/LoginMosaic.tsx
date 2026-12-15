import React, { useEffect, useState } from "react";
import { loginMosaicLayout } from "../lib/loginMosaic";

export default function LoginMosaic({ covers, paused }: { covers: string[]; paused: boolean }) {
  const measure = () => loginMosaicLayout(window.innerWidth, window.innerHeight);
  const [layout, setLayout] = useState(measure);
  useEffect(() => {
    const resize = () => setLayout(measure());
    window.addEventListener("resize", resize);
    return () => window.removeEventListener("resize", resize);
  }, []);
  return <div className={`cover-wall ${paused ? "paused" : ""}`} aria-hidden="true"
    style={{ width: layout.width, height: layout.height, "--cover-width": `${layout.coverWidth}px` } as React.CSSProperties}>
    {Array.from({ length: layout.columns }, (_, column) => <div className="cover-wall-column" key={column}>
      {Array.from({ length: 2 }, (_, repeat) => <div className="cover-wall-cycle" key={repeat}>
        {Array.from({ length: layout.rows }, (_, i) => <img src={covers[(column * Math.max(1, layout.rows % covers.length) + i) % covers.length]} alt="" key={i} decoding="async" />)}
      </div>)}
    </div>)}
  </div>;
}
