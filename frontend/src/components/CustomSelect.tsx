import { useEffect, useRef, useState } from "react";
import { useDismissable } from "../hooks/useDismissable";
import { ChevronDownIcon } from "./Icons";

export interface SelectOption {
  value: string;
  label: string;
}

interface CustomSelectProps {
  value: string;
  options: SelectOption[];
  onChange: (value: string) => void;
  disabled?: boolean;
  placeholder?: string;
}

export function CustomSelect({
  value,
  options,
  onChange,
  disabled = false,
  placeholder = "—",
}: CustomSelectProps) {
  const [open, setOpen] = useState(false);
  const rootRef = useRef<HTMLDivElement>(null);

  const selected = options.find((opt) => opt.value === value);

  useEffect(() => {
    if (disabled) setOpen(false);
  }, [disabled]);

  useDismissable(
    open,
    () => setOpen(false),
    (target) => Boolean(rootRef.current?.contains(target))
  );

  return (
    <div
      ref={rootRef}
      className={`custom-select ${open ? "custom-select--open" : ""} ${
        disabled ? "custom-select--disabled" : ""
      }`}
    >
      <button
        type="button"
        className="custom-select-trigger"
        disabled={disabled}
        aria-expanded={open}
        onClick={() => setOpen((prev) => !prev)}
      >
        <span className="custom-select-value">
          {selected?.label ?? placeholder}
        </span>

        <span
          className={`custom-select-arrow ${open ? "is-open" : ""}`}
          aria-hidden="true"
        >
          <ChevronDownIcon size={12} strokeWidth={1.6} />
        </span>
      </button>

      {open && options.length > 0 && (
        <div className="custom-select-menu" role="listbox">
          {options.map((opt) => (
            <button
              key={opt.value}
              type="button"
              role="option"
              aria-selected={opt.value === value}
              className={`custom-select-option ${
                opt.value === value ? "is-active" : ""
              }`}
              onClick={() => {
                onChange(opt.value);
                setOpen(false);
              }}
            >
              {opt.label}
            </button>
          ))}
        </div>
      )}
    </div>
  );
}