import { Box, Text, Badge } from '@chakra-ui/react';
import { Balance } from '@/types';

interface BalanceCardProps {
  balance: Balance;
}

export function BalanceCard({ balance }: BalanceCardProps) {
  const amount = balance.amount_minor / 100; // Convert from minor units
  const isPositive = amount > 0;
  return (
    <Box p={4} borderWidth={1} borderRadius="md">
      <Text fontWeight="bold">{balance.user_id}</Text>
      <Badge colorScheme={isPositive ? 'green' : 'red'}>
        {isPositive ? '+' : ''}{amount} {balance.currency}
      </Badge>
    </Box>
  );
}