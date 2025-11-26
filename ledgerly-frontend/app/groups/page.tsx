'use client';

import { useEffect } from 'react';
import { useRouter } from 'next/navigation';
import { useQuery } from '@tanstack/react-query';
import { Box, Button, Grid, Heading, Text } from '@chakra-ui/react';
import { groupsApi } from '@/lib/api';
import { Group } from '@/types';
import Link from 'next/link';
import { useAuth } from '@/hooks/useAuth';

export default function GroupsPage() {
  const router = useRouter();
  const { user, isLoading: authLoading } = useAuth();

  const { data: groups, isLoading } = useQuery({
    queryKey: ['groups'],
    queryFn: groupsApi.list,
    enabled: !!user,
  });

  useEffect(() => {
    if (!authLoading && !user) {
      router.push('/login');
    }
  }, [user, authLoading, router]);

  if (authLoading || !user) {
    return <Text>Loading...</Text>;
  }

  if (isLoading) {
    return <Text>Loading...</Text>;
  }

  return (
    <Box p={6}>
      <Heading mb={6}>Groups</Heading>
      <Button mb={4} colorScheme="blue">
        Create Group
      </Button>
      <Grid templateColumns="repeat(auto-fit, minmax(300px, 1fr))" gap={4}>
        {(groups as Group[])?.map((group) => (
          <Box key={group.id} p={4} borderWidth={1} borderRadius="md">
            <Heading size="md">{group.name}</Heading>
            <Text>Currency: {group.currency}</Text>
            <Link href={`/groups/${group.id}`}>
              <Button size="sm" mt={2}>View Group</Button>
            </Link>
          </Box>
        ))}
      </Grid>
    </Box>
  );
}