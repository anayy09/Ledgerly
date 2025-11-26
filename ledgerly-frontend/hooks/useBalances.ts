'use client';

import { useQuery } from '@tanstack/react-query';
import { balancesApi } from '@/lib/api';

export function useBalances(groupId: string) {
  return useQuery({
    queryKey: ['balances', groupId],
    queryFn: () => balancesApi.get(groupId),
    enabled: !!groupId,
  });
}