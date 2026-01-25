
export interface Transaction {
  uuid: string;
  created_at: string;
  name: string;
  amount: number;
  split: number;
  payer: string;
}

export function formatMonthDay(dString: string): string {
  const d = new Date(dString);
  const months = ["Jan", "Feb", "Mar", "Apr", "May", "Jun", "Jul", "Aug", "Sep", "Oct", "Nov", "Dec"];
  const month = months[d.getMonth()];
  const day = d.getDate();
  const suffix = day === 1 || day === 21 || day === 31 ? "st" : day === 2 || day === 22 ? "nd" : day === 3 || day === 23 ? "rd" : "th";
  return `${month} ${day}${suffix}`;
}

// Amount Due (i.e. Unpaid) on the Transaction (lent by the Payer, borrowed by other Parties)
export function calculateAmountDue(transaction: Transaction): number {
  return transaction.amount * (transaction.split / 100);
}
