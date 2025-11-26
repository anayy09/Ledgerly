'use client';

import { useRouter } from 'next/navigation';
import { useForm } from 'react-hook-form';
import { zodResolver } from '@hookform/resolvers/zod';
import { z } from 'zod';
import {
  Box,
  Button,
  FormControl,
  FormErrorMessage,
  Input,
  VStack,
  Text,
  Link,
  useToast,
} from '@chakra-ui/react';
import { useAuth } from '@/hooks/useAuth';
import NextLink from 'next/link';

const signupSchema = z.object({
  name: z.string().min(1, 'Name is required'),
  email: z.string().email('Invalid email'),
  password: z.string().min(6, 'Password must be at least 6 characters'),
  confirmPassword: z.string(),
}).refine((data) => data.password === data.confirmPassword, {
  message: "Passwords don't match",
  path: ['confirmPassword'],
});

type SignupForm = z.infer<typeof signupSchema>;

export default function SignupPage() {
  const router = useRouter();
  const toast = useToast();
  const { signup, isSignupLoading } = useAuth();
  const {
    register,
    handleSubmit,
    formState: { errors },
  } = useForm<SignupForm>({
    resolver: zodResolver(signupSchema),
  });

  const onSubmit = async (data: SignupForm) => {
    try {
      await signup({ email: data.email, password: data.password, name: data.name });
      toast({
        title: 'Signup successful',
        description: 'Please check your email for verification',
        status: 'success',
        duration: 3000,
      });
      router.push('/login');
    } catch (error) {
      toast({
        title: 'Signup failed',
        description: error instanceof Error ? error.message : 'Unknown error',
        status: 'error',
        duration: 3000,
      });
    }
  };

  return (
    <Box maxW="md" mx="auto" mt={8} p={6}>
      <VStack spacing={4} as="form" onSubmit={handleSubmit(onSubmit)}>
        <Text fontSize="2xl" fontWeight="bold">
          Sign Up for Ledgerly
        </Text>
        <FormControl isInvalid={!!errors.name}>
          <Input placeholder="Name" {...register('name')} />
          <FormErrorMessage>{errors.name?.message}</FormErrorMessage>
        </FormControl>
        <FormControl isInvalid={!!errors.email}>
          <Input placeholder="Email" {...register('email')} />
          <FormErrorMessage>{errors.email?.message}</FormErrorMessage>
        </FormControl>
        <FormControl isInvalid={!!errors.password}>
          <Input type="password" placeholder="Password" {...register('password')} />
          <FormErrorMessage>{errors.password?.message}</FormErrorMessage>
        </FormControl>
        <FormControl isInvalid={!!errors.confirmPassword}>
          <Input type="password" placeholder="Confirm Password" {...register('confirmPassword')} />
          <FormErrorMessage>{errors.confirmPassword?.message}</FormErrorMessage>
        </FormControl>
        <Button type="submit" colorScheme="blue" width="full" isLoading={isSignupLoading}>
          Sign Up
        </Button>
        <Text>
          Already have an account?{' '}
          <Link as={NextLink} href="/login" color="blue.500">
            Log in
          </Link>
        </Text>
      </VStack>
    </Box>
  );
}