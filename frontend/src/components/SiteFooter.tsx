import { Container } from "@/components/layout/Container";
import type { TDictionary } from "@/i18n/get-dictionary";

type SiteFooterProps = { dict: TDictionary };

export function SiteFooter({ dict }: SiteFooterProps) {
  return (
    <footer className="mt-24 border-t border-border">
      <Container className="flex flex-col gap-2 py-8 text-sm text-muted-foreground sm:flex-row sm:items-center sm:justify-between">
        <span className="font-semibold text-foreground">{dict.brand}</span>
        <span>{dict.footer.data}</span>
      </Container>
    </footer>
  );
}
