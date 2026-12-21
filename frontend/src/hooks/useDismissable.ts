import { useEffect, useRef } from "react";

/**
 * Closes a popover/menu/confirmation state on outside mousedown or Escape key.
 * Listeners are attached only while `active` is true.
 */
export function useDismissable(
  active: boolean,
  onDismiss: () => void,
  isInside: (target: Node) => boolean
): void {
  const onDismissRef = useRef(onDismiss);
  const isInsideRef = useRef(isInside);

  onDismissRef.current = onDismiss;
  isInsideRef.current = isInside;

  useEffect(() => {
    if (!active) return;

    const handleMouseDown = (event: MouseEvent) => {
      const target = event.target as Node | null;
      if (target && isInsideRef.current(target)) {
        return;
      }
      onDismissRef.current();
    };

    const handleKeyDown = (event: KeyboardEvent) => {
      if (event.key === "Escape") {
        onDismissRef.current();
      }
    };

    document.addEventListener("mousedown", handleMouseDown);
    document.addEventListener("keydown", handleKeyDown);
    return () => {
      document.removeEventListener("mousedown", handleMouseDown);
      document.removeEventListener("keydown", handleKeyDown);
    };
  }, [active]);
}