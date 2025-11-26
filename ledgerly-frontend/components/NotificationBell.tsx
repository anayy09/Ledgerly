import { Box, Button, Menu, MenuButton, MenuItem, MenuList, Text } from '@chakra-ui/react';
import { Bell } from 'lucide-react';

export function NotificationBell() {
  return (
    <Menu>
      <MenuButton as={Button} variant="ghost">
        <Bell />
      </MenuButton>
      <MenuList>
        <MenuItem>No new notifications</MenuItem>
      </MenuList>
    </Menu>
  );
}