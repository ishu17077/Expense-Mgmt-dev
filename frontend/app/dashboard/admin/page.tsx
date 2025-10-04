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
import { Checkbox } from "@/components/ui/checkbox";
import { Search, MoreHorizontal, Share2 } from "lucide-react";

export default function AdminApprovalRules() {
  const [approvalSequence, setApprovalSequence] = useState(false);
  const [approvalPercentage, setApprovalPercentage] = useState(50);

  const users = [
    {
      id: "1",
      name: "John",
      status: "Managed from new application/application",
    },
    {
      id: "2",
      name: "Michael",
      status: "Managed from new application/application",
    },
    {
      id: "3",
      name: "Andreas",
      status: "Managed from new application/application",
    },
  ];

  const sharedUsers = [
    { id: "1", name: "Michael" },
    { id: "2", name: "Andreas" },
  ];

  return (
    <div className="space-y-6 p-6 max-w-6xl mx-auto">
      {/* Header */}
      <div>
        <h1 className="text-3xl font-bold">Admin view (Approval rules)</h1>
      </div>

      <div className="border-t border-gray-200 my-4"></div>

      {/* Main Content Grid */}
      <div className="grid grid-cols-1 lg:grid-cols-3 gap-6">
        {/* Left Column */}
        <div className="space-y-6 lg:col-span-2">
          {/* User Section */}
          <Card>
            <CardHeader className="flex flex-row items-center justify-between pb-3">
              <CardTitle className="text-lg">User</CardTitle>
              <Button variant="outline" size="sm">
                <MoreHorizontal className="w-4 h-4 mr-2" />
                more
              </Button>
            </CardHeader>
            <CardContent className="space-y-4">
              <div className="text-sm text-gray-600">
                Description about rules
              </div>

              <div className="space-y-2">
                <Label className="text-sm font-medium">
                  Approval rule for miscellaneous expenses
                </Label>

                <div className="space-y-3">
                  <div>
                    <Label className="text-sm">Manager:</Label>
                    <div className="flex gap-2 mt-1">
                      <Input placeholder="search" className="flex-1" />
                      <Button variant="outline" size="sm">
                        <Search className="w-4 h-4" />
                      </Button>
                    </div>
                  </div>

                  <div>
                    <Label className="text-sm">Dynamic dropdown</Label>
                    <p className="text-xs text-gray-500 mt-1">
                      Initially the manager set on user record should be set,
                      admin can change manager for approval if required.
                    </p>
                  </div>
                </div>
              </div>
            </CardContent>
          </Card>

          

          {/* Approvals Section */}
          <Card>
            <CardHeader>
              <CardTitle className="text-lg">Approvals</CardTitle>
            </CardHeader>
            <CardContent className="space-y-2">
              <div className="flex items-start gap-2">
                <Badge variant="outline" className="bg-blue-50 text-blue-700">
                  1
                </Badge>
                <p className="text-sm text-gray-600 flex-1">
                  A new program to support the project.
                </p>
              </div>
              <div className="flex items-start gap-2">
                <Badge variant="outline" className="bg-blue-50 text-blue-700">
                  2
                </Badge>
                <p className="text-sm text-gray-600 flex-1">
                  Use full or detailed data by default. We approve request
                  details and to follow changes from tables going on when
                  approved.
                </p>
              </div>
            </CardContent>
          </Card>
        </div>

        {/* Right Column */}
        <div className="space-y-6">
          {/* User Share Section */}
          <Card>
            <CardHeader className="flex flex-row items-center justify-between pb-3">
              <CardTitle className="text-lg">User</CardTitle>
              <Button variant="outline" size="sm">
                <Share2 className="w-4 h-4 mr-2" />
                Share
              </Button>
            </CardHeader>
            <CardContent className="space-y-3">
              {sharedUsers.map((user) => (
                <div
                  key={user.id}
                  className="flex items-center gap-2 p-2 bg-gray-50 rounded"
                >
                  <Badge variant="outline" className="bg-white">
                    {user.name}
                  </Badge>
                </div>
              ))}
            </CardContent>
          </Card>

          {/* Required Section */}
          <Card>
            <CardHeader>
              <CardTitle className="text-lg">Required</CardTitle>
            </CardHeader>
            <CardContent className="space-y-3">
              <div className="p-2 bg-blue-50 rounded border border-blue-200">
                <p className="text-sm text-blue-700">Notify a list for code</p>
              </div>
              <div className="p-2 bg-blue-50 rounded border border-blue-200">
                <p className="text-sm text-blue-700">
                  For use in your own code
                </p>
              </div>
              <div className="p-2 bg-blue-50 rounded border border-blue-200">
                <p className="text-sm text-blue-700">
                  For use in your own code
                </p>
              </div>
            </CardContent>
          </Card>
        </div>
      </div>

      {/* Approvals Expenses Section */}
      <Card>
        <CardHeader>
          <CardTitle className="text-lg">Approvals Expenses:</CardTitle>
        </CardHeader>
        <CardContent>
          <p className="text-sm text-gray-600 leading-relaxed">
            If this field is linked two lines like above mentioned expenses of
            approves matters, then it has to be required goes to which it has
            approved/rejects. Data only requests goes to which and do not.
          </p>
          <p className="text-sm text-gray-600 mt-2 leading-relaxed">
            If this manual approves reports the request, this requires request
            in an unregarded. If one thinks how good approves request to all
            approves at the same line.
          </p>
        </CardContent>
      </Card>

      {/* Approvers Table Section */}
      <Card>
        <CardContent className="p-0">
          <Table>
            <TableHeader>
              <TableRow className="bg-gray-50">
                <TableHead></TableHead>
                <TableHead className="font-semibold">Approvers</TableHead>
                <TableHead className="font-semibold">
                  In average or approved
                </TableHead>
                <TableHead className="font-semibold">
                  If this field is funded there is not only the approval request
                  and/or go to follow company first, before going to allow
                  approvers
                </TableHead>
              </TableRow>
            </TableHeader>
            <TableBody>
              <TableRow>
                <TableCell rowSpan={6} className="bg-gray-50 font-medium">
                  no user's work
                </TableCell>
                <TableCell colSpan={3} className="bg-gray-50">
                  <div className="font-semibold">User</div>
                </TableCell>
                <TableCell className="bg-gray-50 font-medium">
                  Requested
                </TableCell>
              </TableRow>
              {users.map((user, index) => (
                <TableRow key={user.id}>
                  <TableCell className="font-semibold">{index + 1}</TableCell>
                  <TableCell className="font-medium">{user.name}</TableCell>
                  <TableCell></TableCell>
                  <TableCell className="text-sm text-gray-600">
                    {user.status}
                  </TableCell>
                </TableRow>
              ))}
              <TableRow>
                <TableCell colSpan={4} className="bg-blue-50">
                  <div className="font-semibold text-blue-700">
                    Approvers Sequence:
                  </div>
                </TableCell>
              </TableRow>
              <TableRow>
                <TableCell colSpan={4}>
                  <div className="flex items-start gap-3">
                    <Checkbox
                      checked={approvalSequence}
                      onCheckedChange={(checked) =>
                        setApprovalSequence(checked as boolean)
                      }
                    />
                    <div className="text-sm text-gray-600">
                      <p>
                        If this field is ticked here then the above mentioned
                        sequence of approvers matters, that is that the request
                        goes to John, if he approves/rejects then only request
                        goes to which it is.
                      </p>
                      <p className="mt-1">
                        If the required approver expects the request, then
                        expense requests in when-rejected.
                      </p>
                      <p className="mt-1">
                        If not ticked then each approver requests to all
                        approvers at the same time.
                      </p>
                    </div>
                  </div>
                </TableCell>
              </TableRow>
              <TableRow>
                <TableCell colSpan={4} className="bg-green-50">
                  <div className="font-semibold text-green-700">
                    Minimum Approval percentage:
                  </div>
                </TableCell>
              </TableRow>
              <TableRow>
                <TableCell colSpan={4}>
                  <div className="flex items-center gap-4">
                    <Input
                      type="number"
                      value={approvalPercentage}
                      onChange={(e) =>
                        setApprovalPercentage(Number(e.target.value))
                      }
                      className="w-20"
                    />
                    <span className="text-sm text-gray-600">%</span>
                  </div>
                </TableCell>
              </TableRow>
            </TableBody>
          </Table>
        </CardContent>
      </Card>

      {/* Neiman Approval Proceedings */}
      <Card>
        <CardHeader>
          <CardTitle className="text-lg">
            Neiman Approval proceedings:
          </CardTitle>
        </CardHeader>
        <CardContent>
          <div className="flex items-center gap-4">
            <Input type="number" placeholder="%" className="w-20" />
            <p className="text-sm text-gray-600">
              Specify the number of proceedings approvers required in order to
              get the request approved.
            </p>
          </div>
        </CardContent>
      </Card>

      {/* Action Buttons */}
      <div className="flex gap-2 justify-end">
        <Button variant="outline">Cancel</Button>
        <Button className="bg-blue-600 hover:bg-blue-700">Save Rules</Button>
      </div>
    </div>
  );
}
