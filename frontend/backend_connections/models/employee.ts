// enum Role { 
//     admin = "ADMIN", 

// }


export default class Employee {
    //TODO: impl role enum
    constructor(
        public readonly id: number,
        public readonly name: string,
        public readonly email: string,
        public readonly company_id: number,
        public readonly designation: string,
        public readonly role: string,
        public readonly user_id: string,
        public readonly created_at: Date,
        public readonly updated_at: Date,
        //
    ) { }

    public toJSON(): Map<string, any> {
        return new Map<string, any>([
            ["name", this.name],
            ["email", this.email],
            ["company_id", this.company_id],
            ["designation", this.designation],
            ["role", this.role],
            ["user_id", this.user_id]
        ])
    }

    public static fromJSON(employeeMap: Map<string, any>) {
        return new Employee(
            employeeMap.get("id"),
            employeeMap.get("name"),
            employeeMap.get("email"),
            employeeMap.get("company_id"),
            employeeMap.get("designation"),
            employeeMap.get("role"),
            employeeMap.get("user_id"),
            new Date(employeeMap.get("created_at")),
            new Date(employeeMap.get("updated_at"))
        )
    }
}