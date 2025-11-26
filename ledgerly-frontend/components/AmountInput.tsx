import { NumberInput, NumberInputField, NumberInputStepper, NumberIncrementStepper, NumberDecrementStepper } from '@chakra-ui/react';

interface AmountInputProps {
  value: number;
  onChange: (value: number) => void;
  currency?: string;
}

export function AmountInput({ value, onChange, currency }: AmountInputProps) {
  return (
    <NumberInput value={value} onChange={(_, num) => onChange(num)} precision={2} min={0}>
      <NumberInputField />
      <NumberInputStepper>
        <NumberIncrementStepper />
        <NumberDecrementStepper />
      </NumberInputStepper>
    </NumberInput>
  );
}