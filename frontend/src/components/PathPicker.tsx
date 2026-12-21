import { FolderIcon } from "./Icons";

interface PathPickerProps {
  value: string;
  onClick: () => void;
  disabled?: boolean;
  placeholder?: string;
  id?: string;
}

export function PathPicker({
  value,
  onClick,
  disabled = false,
  placeholder = "Выберите папку...",
  id,
}: PathPickerProps) {
  const hasValue = value.trim().length > 0;

  return (
    <div className="path-picker">
      <div
        className={`path-picker-field ${
          !hasValue ? "path-picker-field--empty" : ""
        }`}
        title={hasValue ? value : placeholder}
        aria-readonly="true"
      >
        <span className="path-picker-value">
          {hasValue ? value : placeholder}
        </span>
      </div>

      <button
        id={id}
        type="button"
        className="path-picker-btn"
        onClick={onClick}
        disabled={disabled}
        aria-label="Выбрать папку"
        title="Выбрать папку"
      >
        <FolderIcon size={24} strokeWidth={1.6} />
      </button>
    </div>
  );
}