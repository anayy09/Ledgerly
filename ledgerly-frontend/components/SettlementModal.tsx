import { Box, Button, Modal, ModalBody, ModalCloseButton, ModalContent, ModalHeader, ModalOverlay, Text, VStack } from '@chakra-ui/react';

interface SettlementModalProps {
  isOpen: boolean;
  onClose: () => void;
}

export function SettlementModal({ isOpen, onClose }: SettlementModalProps) {
  return (
    <Modal isOpen={isOpen} onClose={onClose}>
      <ModalOverlay />
      <ModalContent>
        <ModalHeader>Settle Up</ModalHeader>
        <ModalCloseButton />
        <ModalBody>
          <VStack spacing={4}>
            <Text>Settlement suggestions</Text>
            <Button colorScheme="blue">Settle</Button>
          </VStack>
        </ModalBody>
      </ModalContent>
    </Modal>
  );
}