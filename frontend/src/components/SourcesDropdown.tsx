import { useRef, useState } from "react";
import { useDismissable } from "../hooks/useDismissable";
import { ChevronDownIcon } from "./Icons";

const SUPPORTED_SOURCES: string[] = ["animego.me"];

export function SourcesDropdown() {
  const [isOpen, setIsOpen] = useState(false);
  const wrapperRef = useRef<HTMLDivElement>(null);

  useDismissable(
    isOpen,
    () => setIsOpen(false),
    (target) => Boolean(wrapperRef.current?.contains(target))
  );

  return (
    <div className="sources-wrapper" ref={wrapperRef}>
      <button
        type="button"
        className={`sources-trigger ${isOpen ? "sources-trigger--open" : ""}`}
        aria-expanded={isOpen}
        onClick={() => setIsOpen((prev) => !prev)}
      >
        <span>Поддерживаемые источники</span>
        <ChevronDownIcon className="sources-chevron" size={12} strokeWidth={1.4} />
      </button>

      <div className={`sources-panel ${isOpen ? "sources-panel--open" : ""}`}>
        <div className="sources-grid">
          {SUPPORTED_SOURCES.map((name) => (
            <div className="source-chip" key={name}>
              {name}
            </div>
          ))}
        </div>
      </div>
    </div>
  );
}