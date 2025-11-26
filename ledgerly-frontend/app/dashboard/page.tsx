'use client';

import { useEffect } from 'react';
import { useRouter } from 'next/navigation';
import { useQuery } from '@tanstack/react-query';
import { Box, Grid, Heading, Text, VStack } from '@chakra-ui/react';
import { groupsApi, balancesApi } from '@/lib/api';
import { BalanceCard } from '@/components/BalanceCard';
import { ActivityTimeline } from '@/components/ActivityTimeline';
import { Group, Balance } from '@/types';
import { useAuth } from '@/hooks/useAuth';

export default function DashboardPage() {
  const router = useRouter();
  const { user, isLoading: authLoading } = useAuth();

  const { data: groups, isLoading: groupsLoading } = useQuery({
    queryKey: ['groups'],
    queryFn: groupsApi.list,
    enabled: !!user,
  });

  const groupsArray = Array.isArray(groups) ? groups : [];
  const firstGroupId = groupsArray.length > 0 ? groupsArray[0].id : null;

  const { data: balances, isLoading: balancesLoading } = useQuery({
    queryKey: ['balances', firstGroupId],
    queryFn: () => firstGroupId ? balancesApi.get(firstGroupId) : Promise.resolve([]),
    enabled: !!user && !!firstGroupId,
  });

  useEffect(() => {
    if (!authLoading && !user) {
      router.push('/login');
    }
  }, [user, authLoading, router]);

  if (authLoading || !user) {
    return <Text>Loading...</Text>;
  }

  if (groupsLoading || balancesLoading) {
    return <Text>Loading...</Text>;
  }

  return (
    <Box p={6}>
      <Heading mb={6}>Dashboard</Heading>
      <Grid templateColumns="repeat(auto-fit, minmax(300px, 1fr))" gap={6}>
        <VStack align="start" spacing={4}>
          <Heading size="md">Balances</Heading>
          {(balances as Balance[])?.map((balance) => (
            <BalanceCard key={balance.user_id} balance={balance} />
          ))}
        </VStack>
        <VStack align="start" spacing={4}>
          <Heading size="md">Recent Activity</Heading>
          <ActivityTimeline />
        </VStack>
      </Grid>
    </Box>
  );
}