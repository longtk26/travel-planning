"use client";

import {
  AlertDialog,
  AlertDialogAction,
  AlertDialogCancel,
  AlertDialogContent,
  AlertDialogDescription,
  AlertDialogFooter,
  AlertDialogHeader,
  AlertDialogTitle,
} from "@/components/ui/alert-dialog";

export type TConfirm = { title: string; body?: string; action: string; onConfirm: () => void } | null;

/** One controlled confirmation dialog for a page's destructive actions. */
export function ConfirmDialog({ confirm, onClose, cancel }: { confirm: TConfirm; onClose: () => void; cancel: string }) {
  return (
    <AlertDialog open={confirm !== null} onOpenChange={(open) => !open && onClose()}>
      <AlertDialogContent className="rounded-2xl">
        <AlertDialogHeader>
          <AlertDialogTitle>{confirm?.title}</AlertDialogTitle>
          {confirm?.body && <AlertDialogDescription>{confirm.body}</AlertDialogDescription>}
        </AlertDialogHeader>
        <AlertDialogFooter>
          <AlertDialogCancel className="rounded-xl">{cancel}</AlertDialogCancel>
          <AlertDialogAction
            className="rounded-xl"
            onClick={() => {
              confirm?.onConfirm();
              onClose();
            }}
          >
            {confirm?.action}
          </AlertDialogAction>
        </AlertDialogFooter>
      </AlertDialogContent>
    </AlertDialog>
  );
}
