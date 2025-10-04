"use client";
import { useState } from "react";
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card";
import { Button } from "@/components/ui/button";
import { Badge } from "@/components/ui/badge";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { Textarea } from "@/components/ui/textarea";
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@/components/ui/select";
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@/components/ui/table";

interface ApprovalLog {
  id: string;
  approver: string;
  status: "approved" | "rejected" | "pending";
  time: string;
  action: string;
}

export default function AttachReceipt() {
  const [isSubmitted, setIsSubmitted] = useState(false);
  const [formData, setFormData] = useState({
    description: "",
    category: "",
    amount: "",
    currency: "USD",
  });

  const [approvalLogs, setApprovalLogs] = useState<ApprovalLog[]>([
    {
      id: "1",
      approver: "Sarah",
      status: "pending",
      time: "12:44 4th Oct, 2025",
      action: "Approval",
    },
  ]);

  const categories = ["Food", "Travel", "Accommodation", "Supplies", "Other"];
  const currencies = ["USD", "EUR", "GBP", "INR", "JPY", "CAD"];

  const handleSubmit = (e: React.FormEvent) => {
    e.preventDefault();
    setIsSubmitted(true);

    // Add submission log
    const newLog: ApprovalLog = {
      id: Date.now().toString(),
      approver: "System",
      status: "pending",
      time: new Date().toLocaleString("en-US", {
        hour: "2-digit",
        minute: "2-digit",
        day: "numeric",
        month: "short",
        year: "numeric",
      }),
      action: "Submitted for approval",
    };

    setApprovalLogs((prev) => [newLog, ...prev]);
  };

  const handleInputChange = (field: string, value: string) => {
    if (!isSubmitted) {
      setFormData((prev) => ({
        ...prev,
        [field]: value,
      }));
    }
  };

  const getStatusBadge = (status: ApprovalLog["status"]) => {
    switch (status) {
      case "approved":
        return <Badge className="bg-green-500 text-white">Approved</Badge>;
      case "rejected":
        return <Badge className="bg-red-500 text-white">Rejected</Badge>;
      case "pending":
        return <Badge className="bg-yellow-500 text-white">Pending</Badge>;
      default:
        return <Badge variant="outline">Unknown</Badge>;
    }
  };

  return (
    <div className="space-y-6 p-6 max-w-4xl mx-auto">
      {/* Header */}
      <div>
        <h1 className="text-3xl font-bold">Attach Receipt</h1>
      </div>

      <div className="border-t border-gray-200 my-4"></div>

      {/* Main Content */}
      <div className="grid grid-cols-1 lg:grid-cols-2 gap-6">
        {/* Left Column - Form */}
        <div className="space-y-6">
          {/* Description Section */}
          <Card>
            <CardHeader>
              <CardTitle className="text-lg">Description</CardTitle>
            </CardHeader>
            <CardContent className="space-y-4">
              <div className="space-y-2">
                <Label htmlFor="description">Expense Description</Label>
                <Textarea
                  id="description"
                  placeholder="Enter expense description"
                  value={formData.description}
                  onChange={(e) =>
                    handleInputChange("description", e.target.value)
                  }
                  disabled={isSubmitted}
                  className="resize-none"
                />
              </div>

              <div className="space-y-2">
                <Label htmlFor="category">Category</Label>
                <Select
                  value={formData.category}
                  onValueChange={(value) =>
                    handleInputChange("category", value)
                  }
                  disabled={isSubmitted}
                >
                  <SelectTrigger>
                    <SelectValue placeholder="Select category" />
                  </SelectTrigger>
                  <SelectContent>
                    {categories.map((category) => (
                      <SelectItem key={category} value={category}>
                        {category}
                      </SelectItem>
                    ))}
                  </SelectContent>
                </Select>
              </div>
            </CardContent>
          </Card>

          {/* Type Section */}
          <Card>
            <CardHeader>
              <CardTitle className="text-lg">Type</CardTitle>
            </CardHeader>
            <CardContent className="space-y-4">
              <div className="space-y-2">
                <Label>Total amount in currency selection</Label>
                <div className="flex gap-2">
                  <Select
                    value={formData.currency}
                    onValueChange={(value) =>
                      handleInputChange("currency", value)
                    }
                    disabled={isSubmitted}
                  >
                    <SelectTrigger className="w-32">
                      <SelectValue />
                    </SelectTrigger>
                    <SelectContent>
                      {currencies.map((currency) => (
                        <SelectItem key={currency} value={currency}>
                          {currency}
                        </SelectItem>
                      ))}
                    </SelectContent>
                  </Select>
                  <Input
                    type="number"
                    placeholder="0.00"
                    value={formData.amount}
                    onChange={(e) =>
                      handleInputChange("amount", e.target.value)
                    }
                    disabled={isSubmitted}
                    className="flex-1"
                  />
                </div>
                <div className="text-2xl font-bold text-green-600">
                  ${formData.amount || "0"}
                </div>
              </div>
            </CardContent>
          </Card>
        </div>

        {/* Right Column - Info and History */}
        <div className="space-y-6">
          {/* Description Info */}
          <Card>
            <CardHeader>
              <CardTitle className="text-lg">Description</CardTitle>
            </CardHeader>
            <CardContent>
              <p className="text-sm text-gray-600 leading-relaxed">
                Employee can submit expense in any currency (currency in which
                he spent the money in receipt)
              </p>
              <p className="text-sm text-gray-600 mt-2 leading-relaxed">
                In manager's approval dashboard, the amount should get
                auto-converted to base currency of the company with real-time
                today's currency conversion rates.
              </p>
            </CardContent>
          </Card>

          {/* Approval History */}
          <Card>
            <CardHeader>
              <CardTitle className="text-lg">Approval History</CardTitle>
            </CardHeader>
            <CardContent>
              <Table>
                <TableHeader>
                  <TableRow>
                    <TableHead>Approver</TableHead>
                    <TableHead>Status</TableHead>
                    <TableHead>Time</TableHead>
                  </TableRow>
                </TableHeader>
                <TableBody>
                  {approvalLogs.map((log) => (
                    <TableRow key={log.id}>
                      <TableCell className="font-medium">
                        {log.approver}
                      </TableCell>
                      <TableCell>
                        <div className="flex flex-col gap-1">
                          {getStatusBadge(log.status)}
                          <span className="text-xs text-gray-500">
                            {log.action}
                          </span>
                        </div>
                      </TableCell>
                      <TableCell className="text-gray-600">
                        {log.time}
                      </TableCell>
                    </TableRow>
                  ))}
                </TableBody>
              </Table>
            </CardContent>
          </Card>
        </div>
      </div>

      {/* Submit Button */}
      {!isSubmitted && (
        <div className="flex justify-end pt-6">
          <Button
            onClick={handleSubmit}
            className="bg-blue-600 hover:bg-blue-700 text-white px-8 py-2"
            size="lg"
          >
            Submit
          </Button>
        </div>
      )}

      {/* Status Message after submission */}
      {isSubmitted && (
        <Card className="bg-blue-50 border-blue-200">
          <CardContent className="pt-6">
            <div className="text-center">
              <Badge className="bg-blue-500 text-white mb-2">Submitted</Badge>
              <p className="text-blue-700 font-medium">
                Expense submitted successfully. Waiting for manager approval.
              </p>
              <p className="text-blue-600 text-sm mt-1">
                The record is now read-only and pending approval.
              </p>
            </div>
          </CardContent>
        </Card>
      )}

      {/* Demo Controls (for testing) */}
      <div className="flex gap-2 justify-end">
        <Button
          variant="outline"
          onClick={() => {
            setIsSubmitted(false);
            setApprovalLogs([
              {
                id: "1",
                approver: "Sarah",
                status: "pending",
                time: "12:44 4th Oct, 2025",
                action: "Approval",
              },
            ]);
          }}
        >
          Reset Form
        </Button>

        {isSubmitted && (
          <>
            <Button
              variant="outline"
              className="bg-green-50 text-green-700 border-green-200"
              onClick={() => {
                const newLog: ApprovalLog = {
                  id: Date.now().toString(),
                  approver: "Manager John",
                  status: "approved",
                  time: new Date().toLocaleString("en-US", {
                    hour: "2-digit",
                    minute: "2-digit",
                    day: "numeric",
                    month: "short",
                    year: "numeric",
                  }),
                  action: "Approved",
                };
                setApprovalLogs((prev) => [newLog, ...prev]);
              }}
            >
              Simulate Approval
            </Button>
            <Button
              variant="outline"
              className="bg-red-50 text-red-700 border-red-200"
              onClick={() => {
                const newLog: ApprovalLog = {
                  id: Date.now().toString(),
                  approver: "Manager John",
                  status: "rejected",
                  time: new Date().toLocaleString("en-US", {
                    hour: "2-digit",
                    minute: "2-digit",
                    day: "numeric",
                    month: "short",
                    year: "numeric",
                  }),
                  action: "Rejected",
                };
                setApprovalLogs((prev) => [newLog, ...prev]);
              }}
            >
              Simulate Rejection
            </Button>
          </>
        )}
      </div>
    </div>
  );
}
