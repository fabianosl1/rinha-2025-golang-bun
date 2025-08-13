export type ServiceInfo = {
    name: string
    endpoint: string
    tax: number
}

export type Payment = {
  correlationId: string;
  amount: number;
  requestedAt: string;
}

 export const defaultService = {
    name: 'default',
    endpoint: "http://payment-processor-default:8080",
    tax: 0.05
}

export const fallbackService = {
    name: 'fallback',
    endpoint: "http://payment-processor-fallback:8080",
    tax: 0.08
}

export async function makePostPayment(payment: string, service: ServiceInfo) {
    const response = await fetch(service.endpoint + "/payments", {
      headers: { "Content-Type" : "application/json" },
      method: 'POST',
      body: payment,
    })
  
    return {success: response.status === 200, isDuplicated: response.status === 422 }
}
