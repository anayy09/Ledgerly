'use client';

import { useState } from 'react';
import { useForm } from 'react-hook-form';
import { zodResolver } from '@hookform/resolvers/zod';
import { z } from 'zod';
import {
  Box,
  Button,
  FormControl,
  FormErrorMessage,
  Input,
  Select,
  VStack,
  NumberInput,
  NumberInputField,
  NumberInputStepper,
  NumberIncrementStepper,
  NumberDecrementStepper,
  useToast,
} from '@chakra-ui/react';
import { useMutation, useQueryClient } from '@tanstack/react-query';
import { expensesApi } from '@/lib/api';

const expenseSchema = z.object({
  description: z.string().min(1, 'Description is required'),
  category: z.string().min(1, 'Category is required'),
  amount: z.number().positive('Amount must be positive'),
  currency: z.string(),
  date: z.string(),
  notes: z.string().optional(),
  splits: z.array(z.object({
    user_id: z.string(),
    share_minor: z.number(),
    method: z.enum(['equal', 'percent', 'shares', 'itemized']),
    item_ref: z.string().optional(),
  })),
});

type ExpenseForm = z.infer<typeof expenseSchema>;

interface ExpenseFormProps {
  groupId: string;
  onSuccess?: () => void;
}

export function ExpenseForm({ groupId, onSuccess }: ExpenseFormProps) {
  const toast = useToast();
  const queryClient = useQueryClient();

  const { register, handleSubmit, formState: { errors } } = useForm<ExpenseForm>({
    resolver: zodResolver(expenseSchema),
    defaultValues: {
      currency: 'USD',
      date: new Date().toISOString().split('T')[0],
      splits: [],
    },
  });

  const createExpenseMutation = useMutation({
    mutationFn: expensesApi.create,
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['expenses', groupId] });
      toast({ title: 'Expense added', status: 'success' });
      onSuccess?.();
    },
  });

  const onSubmit = (data: ExpenseForm) => {
    createExpenseMutation.mutate({
      group_id: groupId,
      description: data.description,
      category: data.category,
      currency: data.currency,
      amount_minor: Math.round(data.amount * 100), // Convert to minor units
      exchange_rate: 1000000, // 1:1 exchange rate
      date: data.date,
      notes: data.notes,
      splits: data.splits,
      is_recurring: false,
      idempotency_key: crypto.randomUUID(),
    });
  };

  return (
    <Box as="form" onSubmit={handleSubmit(onSubmit)} p={6}>
      <VStack spacing={4}>
        <FormControl isInvalid={!!errors.description}>
          <Input placeholder="Description" {...register('description')} />
          <FormErrorMessage>{errors.description?.message}</FormErrorMessage>
        </FormControl>
        <FormControl isInvalid={!!errors.category}>
          <Select placeholder="Select category" {...register('category')}>
            <option value="food">Food</option>
            <option value="transport">Transport</option>
            <option value="entertainment">Entertainment</option>
            <option value="utilities">Utilities</option>
            <option value="other">Other</option>
          </Select>
          <FormErrorMessage>{errors.category?.message}</FormErrorMessage>
        </FormControl>
        <FormControl isInvalid={!!errors.amount}>
          <NumberInput>
            <NumberInputField placeholder="Amount" {...register('amount', { valueAsNumber: true })} />
            <NumberInputStepper>
              <NumberIncrementStepper />
              <NumberDecrementStepper />
            </NumberInputStepper>
          </NumberInput>
          <FormErrorMessage>{errors.amount?.message}</FormErrorMessage>
        </FormControl>
        <Select {...register('currency')}>
          <option value="USD">USD</option>
          <option value="EUR">EUR</option>
        </Select>
        <FormControl>
          <Input type="date" {...register('date')} />
        </FormControl>
        <FormControl>
          <Input placeholder="Notes (optional)" {...register('notes')} />
        </FormControl>
        <Button type="submit" colorScheme="blue" isLoading={createExpenseMutation.isPending}>
          Add Expense
        </Button>
      </VStack>
    </Box>
  );
}