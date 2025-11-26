'use client';

import { Box, Heading } from '@chakra-ui/react';
import { BarChart, Bar, XAxis, YAxis, CartesianGrid, Tooltip, ResponsiveContainer } from 'recharts';

const data = [
  { name: 'Food', amount: 200 },
  { name: 'Transport', amount: 150 },
  { name: 'Entertainment', amount: 100 },
];

export default function AnalyticsPage() {
  return (
    <Box p={6}>
      <Heading mb={6}>Analytics</Heading>
      <ResponsiveContainer width="100%" height={400}>
        <BarChart data={data}>
          <CartesianGrid strokeDasharray="3 3" />
          <XAxis dataKey="name" />
          <YAxis />
          <Tooltip />
          <Bar dataKey="amount" fill="#8884d8" />
        </BarChart>
      </ResponsiveContainer>
    </Box>
  );
}