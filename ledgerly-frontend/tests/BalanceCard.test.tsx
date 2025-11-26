import { render, screen } from '@testing-library/react';
import { BalanceCard } from '@/components/BalanceCard';
import { Balance } from '@/types';

const mockBalance: Balance = {
  userId: 'user1',
  amount: 50,
  currency: 'USD',
};

describe('BalanceCard', () => {
  it('renders balance correctly', () => {
    render(<BalanceCard balance={mockBalance} />);
    expect(screen.getByText('user1')).toBeInTheDocument();
    expect(screen.getByText('+50 USD')).toBeInTheDocument();
  });
});