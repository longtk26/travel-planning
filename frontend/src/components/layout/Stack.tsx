import type { HTMLAttributes } from "react";
import { cn } from "@/lib/utils";

type StackProps = HTMLAttributes<HTMLDivElement> & {
  gap?: "xs" | "sm" | "md" | "lg" | "xl" | "2xl";
  direction?: "row" | "col";
};

const gapMap = {
  xs: "gap-1.5",
  sm: "gap-3",
  md: "gap-4",
  lg: "gap-6",
  xl: "gap-8",
  "2xl": "gap-12",
};

export function Stack({ gap = "md", direction = "col", className, children, ...props }: StackProps) {
  return (
    <div
      className={cn("flex", direction === "col" ? "flex-col" : "flex-row", gapMap[gap], className)}
      {...props}
    >
      {children}
    </div>
  );
}
