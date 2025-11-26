import { Box, Table, Tbody, Td, Th, Thead, Tr } from '@chakra-ui/react';

interface DataTableProps {
  data: any[];
  columns: { key: string; label: string }[];
}

export function DataTable({ data, columns }: DataTableProps) {
  return (
    <Box overflowX="auto">
      <Table>
        <Thead>
          <Tr>
            {columns.map(col => (
              <Th key={col.key}>{col.label}</Th>
            ))}
          </Tr>
        </Thead>
        <Tbody>
          {data.map((row, i) => (
            <Tr key={i}>
              {columns.map(col => (
                <Td key={col.key}>{row[col.key]}</Td>
              ))}
            </Tr>
          ))}
        </Tbody>
      </Table>
    </Box>
  );
}