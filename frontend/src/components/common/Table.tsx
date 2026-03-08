import './Table.css';

interface TableProps {
  children: React.ReactNode;
}

export default function Table({ children }: TableProps) {
  return (
    <div className="table-container">
      <table className="table">{children}</table>
    </div>
  );
}

interface TableHeaderProps {
  children: React.ReactNode;
}

export function TableHeader({ children }: TableHeaderProps) {
  return <thead className="table-header">{children}</thead>;
}

interface TableBodyProps {
  children: React.ReactNode;
}

export function TableBody({ children }: TableBodyProps) {
  return <tbody className="table-body">{children}</tbody>;
}

interface TableRowProps {
  children: React.ReactNode;
}

export function TableRow({ children }: TableRowProps) {
  return <tr className="table-row">{children}</tr>;
}

interface TableCellProps {
  children: React.ReactNode;
  header?: boolean;
}

export function TableCell({ children, header = false }: TableCellProps) {
  const Component = header ? 'th' : 'td';
  return <Component className="table-cell">{children}</Component>;
}
