
export default class Company {
    constructor(
        public readonly id: number,
        public readonly name: string,
        public readonly address: string,
        public readonly currency_code: string,
        public readonly is_active: boolean,
        public readonly created_at: Date,
        public readonly updated_at: Date,
    ) { }

    public toJSON(): Map<string, any> {
        return new Map<string, any>([
            ["name", this.name],
            ["address", this.address],
            ["currency_code", this.currency_code],
            ["is_active", this.is_active],
        ])
    }

    public static fromJSON(companyMap: Map<string, any>): Company {
        return new Company(
            companyMap.get("id"),
            companyMap.get("name"),
            companyMap.get("address"),
            companyMap.get("currency_code"),
            companyMap.get("is_active"),
            new Date(companyMap.get("created_at")),
            new Date(companyMap.get("updated_at")),
        )
    }
}