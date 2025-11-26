import { Box, Heading, Text } from '@chakra-ui/react';
import { Group } from '@/types';

interface GroupHeaderProps {
  group: Group;
}

export function GroupHeader({ group }: GroupHeaderProps) {
  return (
    <Box>
      <Heading>{group.name}</Heading>
      <Text>{group.currency}</Text>
    </Box>
  );
}