'use client';

import { useQuery } from '@tanstack/react-query';
import { useParams } from 'next/navigation';
import { Box, Button, Grid, Heading, Text, VStack } from '@chakra-ui/react';
import { groupsApi, expensesApi, balancesApi } from '@/lib/api';
import { BalanceCard } from '@/components/BalanceCard';
import { Balance, Expense, Group } from '@/types';

export default function GroupDetailPage() {
  const params = useParams();
  const groupId = params.id as string;

  const { data: group, isLoading: groupLoading } = useQuery({
    queryKey: ['groups', groupId],
    queryFn: () => groupsApi.get(groupId),
  });

  const { data: expenses, isLoading: expensesLoading } = useQuery({
    queryKey: ['expenses', groupId],
    queryFn: () => expensesApi.list(groupId),
  });

  const { data: balances, isLoading: balancesLoading } = useQuery({
    queryKey: ['balances', groupId],
    queryFn: () => balancesApi.get(groupId),
  });

  if (groupLoading || expensesLoading || balancesLoading) {
    return <Text>Loading...</Text>;
  }

  return (
    <Box p={6}>
      <Heading mb={6}>{(group as Group)?.name}</Heading>
      <Grid templateColumns="repeat(auto-fit, minmax(300px, 1fr))" gap={6}>
        <VStack align="start" spacing={4}>
          <Heading size="md">Balances</Heading>
          {(balances as Balance[])?.map((balance) => (
            <BalanceCard key={balance.user_id} balance={balance} />
          ))}
        </VStack>
        <VStack align="start" spacing={4}>
          <Heading size="md">Expenses</Heading>
          <Button colorScheme="blue">Add Expense</Button>
          {(expenses as Expense[])?.map((expense) => (
            <Box key={expense.id} p={2} borderWidth={1} borderRadius="md">
              <Text>{expense.description}</Text>
              <Text>{expense.amount_minor / 100} {expense.currency}</Text>
            </Box>
          ))}
        </VStack>
      </Grid>
    </Box>
  );
}