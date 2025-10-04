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

interface Approval {
  id: string;
  approvalSubject: string;
  requestOwner: string;
  category: string;
  requestStatus: string;
  totalAmount: string;
}

export default function ApprovalsTable() {
  const [approvals, setApprovals] = useState<Approval[]>([
    {
      id: "1",
      approvalSubject: "none",
      requestOwner: "Sarah",
      category: "Food",
      requestStatus: "Pending",
      totalAmount: "$65.6 (x 10) = 49896",
    },
    {
      id: "2",
      approvalSubject: "Office Supplies",
      requestOwner: "John",
      category: "Supplies",
      requestStatus: "Pending",
      totalAmount: "$120.00",
    },
    {
      id: "3",
      approvalSubject: "Team Lunch",
      requestOwner: "Mike",
      category: "Food",
      requestStatus: "Pending",
      totalAmount: "$200.50",
    },
  ]);

  const handleApprove = (id: string) => {
    setApprovals((prevApprovals) =>
      prevApprovals.map((approval) =>
        approval.id === id
          ? { ...approval, requestStatus: "Approved" }
          : approval
      )
    );
  };

  const handleReject = (id: string) => {
    setApprovals((prevApprovals) =>
      prevApprovals.map((approval) =>
        approval.id === id
          ? { ...approval, requestStatus: "Rejected" }
          : approval
      )
    );
  };

  const getStatusBadge = (status: string) => {
    switch (status) {
      case "Approved":
        return (
          <Badge className="bg-green-500 hover:bg-green-600 text-white">
            Approved
          </Badge>
        );
      case "Rejected":
        return (
          <Badge className="bg-red-500 hover:bg-red-600 text-white">
            Rejected
          </Badge>
        );
      default:
        return (
          <Badge
            variant="outline"
            className="bg-yellow-50 text-yellow-700 border-yellow-200"
          >
            Pending
          </Badge>
        );
    }
  };

  const isActionDisabled = (status: string) => {
    return status !== "Pending";
  };

  return (
    <div className="space-y-4 p-6">
      <h2 className="text-2xl font-bold">Approvals to review</h2>

      <Table>
        <TableHeader>
          <TableRow>
            <TableHead className="w-[200px]">Approval Subject</TableHead>
            <TableHead>Request Owner</TableHead>
            <TableHead>Category</TableHead>
            <TableHead>Request Status</TableHead>
            <TableHead className="text-right">
              Total amount (in temporary currency)
            </TableHead>
            <TableHead className="text-center">Approve</TableHead>
            <TableHead className="text-center">Reject</TableHead>
          </TableRow>
        </TableHeader>
        <TableBody>
          {approvals.map((approval) => (
            <TableRow key={approval.id}>
              <TableCell className="font-medium">
                {approval.approvalSubject}
              </TableCell>
              <TableCell>{approval.requestOwner}</TableCell>
              <TableCell>
                <Badge
                  variant="outline"
                  className="bg-blue-50 text-blue-700 border-blue-200"
                >
                  {approval.category}
                </Badge>
              </TableCell>
              <TableCell>{getStatusBadge(approval.requestStatus)}</TableCell>
              <TableCell className="text-right font-medium">
                {approval.totalAmount}
              </TableCell>
              <TableCell className="text-center">
                {!isActionDisabled(approval.requestStatus) ? (
                  <Button
                    size="sm"
                    className="bg-green-600 hover:bg-green-700 text-white"
                    onClick={() => handleApprove(approval.id)}
                  >
                    Approve
                  </Button>
                ) : (
                  <Button
                    size="sm"
                    variant="outline"
                    disabled
                    className="text-gray-400"
                  >
                    Approve
                  </Button>
                )}
              </TableCell>
              <TableCell className="text-center">
                {!isActionDisabled(approval.requestStatus) ? (
                  <Button
                    size="sm"
                    variant="outline"
                    className="border-red-500 text-red-600 hover:bg-red-50"
                    onClick={() => handleReject(approval.id)}
                  >
                    Reject
                  </Button>
                ) : (
                  <Button
                    size="sm"
                    variant="outline"
                    disabled
                    className="text-gray-400"
                  >
                    Reject
                  </Button>
                )}
              </TableCell>
            </TableRow>
          ))}
        </TableBody>
      </Table>
    </div>
  );
}
