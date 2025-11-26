import { Badge } from '@chakra-ui/react';

interface CurrencyBadgeProps {
  currency: string;
}

export function CurrencyBadge({ currency }: CurrencyBadgeProps) {
  return <Badge>{currency}</Badge>;
}