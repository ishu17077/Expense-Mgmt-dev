"use client";
import { useState } from "react";
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@/components/ui/table";
import { Button } from "@/components/ui/button";
import { Badge } from "@/components/ui/badge";
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card";
import { Upload, Camera } from "lucide-react";
import Dialog from "@/components/ui/dialog";

interface Expense {
  id: string;
  employee: string;
  description: string;
  date: string;
  category: string;
  paidBy: string;
  remarks: string;
  amount: string;
  status: "draft" | "submitted" | "waiting_approval" | "approved";
}

export default function ExpensesUpload() {
  const [isDialogOpen, setIsDialogOpen] = useState(false);
  const [expenses, setExpenses] = useState<Expense[]>([
    {
      id: "1",
      employee: "Sarah",
      description: "Restaurant bill",
      date: "4th Oct, 2025",
      category: "Food",
      paidBy: "Sarah",
      remarks: "None",
      amount: "5000 rs",
      status: "submitted",
    },
  ]);

  const [newExpense, setNewExpense] = useState({
    description: "",
    date: "",
    category: "",
    paidBy: "",
    remarks: "",
    amount: "",
  });

  const stats = [
    { label: "To submit", amount: "5/6/7 rs", status: "draft" },
    {
      label: "Waiting approval",
      amount: "33674 rs",
      status: "waiting_approval",
    },
    { label: "Approved", amount: "500 rs", status: "approved" },
  ];

  const getStatusBadge = (status: Expense["status"]) => {
    switch (status) {
      case "draft":
        return (
          <Badge variant="outline" className="bg-gray-100 text-gray-700">
            Draft
          </Badge>
        );
      case "submitted":
        return <Badge className="bg-blue-500 text-white">Submitted</Badge>;
      case "waiting_approval":
        return (
          <Badge className="bg-yellow-500 text-white">Waiting Approval</Badge>
        );
      case "approved":
        return <Badge className="bg-green-500 text-white">Approved</Badge>;
      default:
        return <Badge variant="outline">Unknown</Badge>;
    }
  };

  const handleFileUpload = (event: React.ChangeEvent<HTMLInputElement>) => {
    const file = event.target.files?.[0];
    if (file) {
      // Simulate OCR processing
      setTimeout(() => {
        const newExpense: Expense = {
          id: Date.now().toString(),
          employee: "Sarah",
          description: "OCR Extracted Description",
          date: new Date().toLocaleDateString("en-US", {
            day: "numeric",
            month: "short",
            year: "numeric",
          }),
          category: "Food",
          paidBy: "Sarah",
          remarks: "OCR extracted",
          amount: "1000 rs",
          status: "draft",
        };
        setExpenses((prev) => [newExpense, ...prev]);
      }, 1000);
    }
  };

  const handleTakePhoto = () => {
    // Simulate camera capture and OCR
    setTimeout(() => {
      const newExpense: Expense = {
        id: Date.now().toString(),
        employee: "Sarah",
        description: "Photo Receipt",
        date: new Date().toLocaleDateString("en-US", {
          day: "numeric",
          month: "short",
          year: "numeric",
        }),
        category: "Food",
        paidBy: "Sarah",
        remarks: "From photo",
        amount: "1500 rs",
        status: "draft",
      };
      setExpenses((prev) => [newExpense, ...prev]);
    }, 1000);
  };

  return (
    <div className="space-y-6 p-6">
      {/* Header */}
      <div>
        <div className="flex items-center justify-between">
          <h1 className="text-3xl font-bold">Upload</h1>
          <div>
            <Button onClick={() => setIsDialogOpen(true)}>Add</Button>
          </div>
        </div>
      </div>

      {/* Stats Cards */}
      <div className="grid grid-cols-1 md:grid-cols-3 gap-4">
        {stats.map((stat, index) => (
          <Card
            key={index}
            className={
              stat.status === "draft"
                ? "border-blue-200 bg-blue-50"
                : stat.status === "waiting_approval"
                ? "border-yellow-200 bg-yellow-50"
                : "border-green-200 bg-green-50"
            }
          >
            <CardHeader className="pb-2">
              <CardTitle className="text-sm font-medium text-gray-600">
                {stat.label}
              </CardTitle>
            </CardHeader>
            <CardContent>
              <div className="text-2xl font-bold text-gray-900">
                {stat.amount}
              </div>
            </CardContent>
          </Card>
        ))}
      </div>

      <div className="border-t border-gray-200 my-4"></div>

      {/* Upload Options (page fallback) */}
      <div className="flex flex-col sm:flex-row gap-4 mb-6">
        <div className="flex-1">
          <label className="flex flex-col items-center justify-center w-full h-32 border-2 border-dashed border-gray-300 rounded-lg cursor-pointer bg-gray-50 hover:bg-gray-100">
            <div className="flex flex-col items-center justify-center pt-5 pb-6">
              <Upload className="w-8 h-8 mb-2 text-gray-500" />
              <p className="mb-1 text-sm text-gray-500">
                <span className="font-semibold">Upload Receipt</span>
              </p>
              <p className="text-xs text-gray-500">PNG, JPG, PDF up to 10MB</p>
            </div>
            <input
              type="file"
              className="hidden"
              accept=".png,.jpg,.jpeg,.pdf"
              onChange={handleFileUpload}
            />
          </label>
        </div>

        <div className="flex-1">
          <Button
            onClick={handleTakePhoto}
            className="w-full h-32 flex flex-col gap-2 bg-white border-2 border-dashed border-gray-300 hover:bg-gray-50 text-gray-700"
            variant="outline"
          >
            <Camera className="w-8 h-8" />
            <span className="font-semibold">Take Photo</span>
            <span className="text-xs">Use camera to capture receipt</span>
          </Button>
        </div>
      </div>

      {/* Dialog with upload options (opens when Add clicked) */}
      <Dialog open={isDialogOpen} onOpenChange={setIsDialogOpen} title="Add Expense">
        <div className="grid grid-cols-1 sm:grid-cols-2 gap-4">
          <div>
            <label className="flex flex-col items-center justify-center w-full h-40 border-2 border-dashed border-gray-300 rounded-lg cursor-pointer bg-gray-50 hover:bg-gray-100">
              <div className="flex flex-col items-center justify-center pt-5 pb-6">
                <Upload className="w-8 h-8 mb-2 text-gray-500" />
                <p className="mb-1 text-sm text-gray-500">
                  <span className="font-semibold">Upload Receipt</span>
                </p>
                <p className="text-xs text-gray-500">PNG, JPG, PDF up to 10MB</p>
              </div>
              <input
                type="file"
                className="hidden"
                accept=".png,.jpg,.jpeg,.pdf"
                onChange={(e) => {
                  handleFileUpload(e);
                  setIsDialogOpen(false);
                }}
              />
            </label>
          </div>

          <div>
            <Button
              onClick={() => {
                handleTakePhoto();
                setIsDialogOpen(false);
              }}
              className="w-full h-40 flex flex-col gap-2 bg-white border-2 border-dashed border-gray-300 hover:bg-gray-50 text-gray-700"
              variant="outline"
            >
              <Camera className="w-8 h-8" />
              <span className="font-semibold">Take Photo</span>
              <span className="text-xs">Use camera to capture receipt</span>
            </Button>
          </div>
        </div>
      </Dialog>

      {/* Employee Expenses Table */}
      <div>
        <h3 className="text-lg font-semibold mb-4">Employee</h3>
        <div className="border rounded-lg">
          <Table>
            <TableHeader>
              <TableRow className="bg-gray-50">
                <TableHead className="w-[120px]">Description</TableHead>
                <TableHead className="w-[120px]">Date</TableHead>
                <TableHead className="w-[100px]">Category</TableHead>
                <TableHead className="w-[100px]">Paid By</TableHead>
                <TableHead className="w-[100px]">Remarks</TableHead>
                <TableHead className="w-[100px] text-right">Amount</TableHead>
                <TableHead className="w-[120px]">Status</TableHead>
              </TableRow>
            </TableHeader>
            <TableBody>
              {expenses.map((expense) => (
                <TableRow key={expense.id}>
                  <TableCell className="font-medium">
                    {expense.description}
                  </TableCell>
                  <TableCell>{expense.date}</TableCell>
                  <TableCell>
                    <Badge
                      variant="outline"
                      className="bg-blue-50 text-blue-700"
                    >
                      {expense.category}
                    </Badge>
                  </TableCell>
                  <TableCell>{expense.paidBy}</TableCell>
                  <TableCell className="text-gray-500">
                    {expense.remarks}
                  </TableCell>
                  <TableCell className="text-right font-semibold">
                    {expense.amount}
                  </TableCell>
                  <TableCell>
                    <div className="flex flex-col gap-1">
                      {getStatusBadge(expense.status)}
                      {expense.status === "submitted" && (
                        <span className="text-xs text-gray-500">$rate</span>
                      )}
                    </div>
                  </TableCell>
                </TableRow>
              ))}
              {/* Empty rows for layout */}
              {expenses.length < 3 &&
                Array.from({ length: 3 - expenses.length }).map((_, index) => (
                  <TableRow key={`empty-${index}`}>
                    <TableCell colSpan={7} className="h-12"></TableCell>
                  </TableRow>
                ))}
            </TableBody>
          </Table>
        </div>
      </div>
    </div>
  );
}
