'use client';

import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query';
import { expensesApi } from '@/lib/api';
import { Expense, CreateExpenseRequest, PaginatedResponse } from '@/types';

export function useExpenses(groupId: string, filters?: any) {
  const queryClient = useQueryClient();

  const { data: expenses, isLoading } = useQuery({
    queryKey: ['expenses', groupId, filters],
    queryFn: async (): Promise<Expense[]> => {
      const response = await expensesApi.list(groupId, filters) as PaginatedResponse<Expense>;
      return response.data;
    },
    enabled: !!groupId,
  });

  const createExpenseMutation = useMutation({
    mutationFn: async (data: Omit<CreateExpenseRequest, 'idempotency_key'>) => {
      const idempotencyKey = crypto.randomUUID();
      return expensesApi.create({ ...data, idempotency_key: idempotencyKey });
    },
    onMutate: async (newExpense) => {
      // Cancel outgoing refetches
      await queryClient.cancelQueries({ queryKey: ['expenses', groupId] });

      // Snapshot previous value
      const previousExpenses = queryClient.getQueryData(['expenses', groupId]);

      // Optimistically update
      const optimisticExpense: Expense = {
        id: `temp-${Date.now()}`,
        group_id: groupId,
        created_by: '', // Will be filled by backend
        description: newExpense.description,
        category: newExpense.category,
        currency: newExpense.currency,
        amount_minor: newExpense.amount_minor,
        exchange_rate: newExpense.exchange_rate,
        date: newExpense.date,
        notes: newExpense.notes,
        has_attachment: false,
        attachment_key: newExpense.attachment_key,
        is_recurring: newExpense.is_recurring,
        recurrence_rule: newExpense.recurrence_rule,
        created_at: new Date().toISOString(),
        updated_at: new Date().toISOString(),
        version: 1,
        user: {} as any, // Placeholder
        splits: newExpense.splits.map(s => ({ ...s, id: '', expense_id: '', user: {} as any })),
      };

      queryClient.setQueryData(['expenses', groupId], (old: Expense[] | undefined) => {
        return old ? [optimisticExpense, ...old] : [optimisticExpense];
      });

      return { previousExpenses, optimisticExpense };
    },
    onError: (err, newExpense, context) => {
      // Rollback on error
      if (context?.previousExpenses) {
        queryClient.setQueryData(['expenses', groupId], context.previousExpenses);
      }
    },
    onSettled: () => {
      queryClient.invalidateQueries({ queryKey: ['expenses', groupId] });
      queryClient.invalidateQueries({ queryKey: ['balances', groupId] });
    },
  });

  const updateExpenseMutation = useMutation({
    mutationFn: ({ id, data }: { id: string; data: CreateExpenseRequest }) =>
      expensesApi.update(id, data),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['expenses', groupId] });
      queryClient.invalidateQueries({ queryKey: ['balances', groupId] });
    },
  });

  const deleteExpenseMutation = useMutation({
    mutationFn: (id: string) => expensesApi.delete(id),
    onMutate: async (id) => {
      await queryClient.cancelQueries({ queryKey: ['expenses', groupId] });
      const previousExpenses = queryClient.getQueryData(['expenses', groupId]);

      queryClient.setQueryData(['expenses', groupId], (old: Expense[] | undefined) => {
        return old ? old.filter(e => e.id !== id) : [];
      });

      return { previousExpenses };
    },
    onError: (err, id, context) => {
      if (context?.previousExpenses) {
        queryClient.setQueryData(['expenses', groupId], context.previousExpenses);
      }
    },
    onSettled: () => {
      queryClient.invalidateQueries({ queryKey: ['expenses', groupId] });
      queryClient.invalidateQueries({ queryKey: ['balances', groupId] });
    },
  });

  return {
    expenses,
    isLoading,
    createExpense: createExpenseMutation.mutateAsync,
    updateExpense: updateExpenseMutation.mutateAsync,
    deleteExpense: deleteExpenseMutation.mutateAsync,
    isCreating: createExpenseMutation.isPending,
    isUpdating: updateExpenseMutation.isPending,
    isDeleting: deleteExpenseMutation.isPending,
  };
}

export function useExpense(id: string) {
  return useQuery({
    queryKey: ['expenses', id],
    queryFn: () => expensesApi.get(id),
    enabled: !!id,
  });
}