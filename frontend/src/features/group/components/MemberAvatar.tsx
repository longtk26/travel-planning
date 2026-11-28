import { UserRound } from "lucide-react";
import { Avatar, AvatarFallback, AvatarImage } from "@/components/ui/avatar";
import { initials } from "@/features/auth/components/AccountMenu";
import { cn } from "@/lib/utils";
import type { TMember } from "../types";

/** The member's Google photo; initials when the account has none; a placeholder for someone without an account yet. */
export function MemberAvatar({ member, className }: { member: Pick<TMember, "name" | "avatar_url" | "is_guest">; className?: string }) {
  return (
    <Avatar className={cn("size-9", className)}>
      {member.avatar_url && <AvatarImage src={member.avatar_url} alt="" referrerPolicy="no-referrer" />}
      <AvatarFallback
        className={cn(
          "text-xs font-semibold",
          member.is_guest ? "border border-dashed border-border bg-muted text-muted-foreground" : "bg-secondary text-secondary-foreground",
        )}
      >
        {member.is_guest ? <UserRound className="size-4" aria-hidden /> : initials(member.name)}
      </AvatarFallback>
    </Avatar>
  );
}
