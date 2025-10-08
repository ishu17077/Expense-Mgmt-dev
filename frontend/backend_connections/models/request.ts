export default class Request {
    constructor(
        private readonly id: number,
        private readonly to: number,
        //TODO: Impl status enum
        private readonly status: string,
        private readonly receipt_id: number,
        private readonly company_id: number,
        private readonly step_id: number,
        private readonly created_at: Date,
        private readonly updated_at: Date,
    ) { }


    public toJSON(): Map<string, any> {
        //! We only need to update status and request id can be accepted as param
        return new Map<string, any>([
            ["status", this.status]
        ])
    }

    public static fromJSON(requestMap: Map<string, any>): Request {
        return new Request(
            requestMap.get("id"),
            requestMap.get("to"),
            requestMap.get("status"),
            requestMap.get("receipt_id"),
            requestMap.get("company_id"),
            requestMap.get("step_id"),
            new Date(requestMap.get("created_at")),
            new Date(requestMap.get("updated_at")),
        )
    }
}