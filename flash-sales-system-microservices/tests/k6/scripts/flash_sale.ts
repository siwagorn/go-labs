import http from 'k6/http';
import { check } from 'k6';
import type { Options } from 'k6/options';

const BASE_URL = __ENV.BASE_URL || 'http://localhost:8083';
const SKU = __ENV.SKU || 'NIKE-GX2-AG-42';
const RUN_ID = __ENV.RUN_ID || Date.now().toString();

export const options: Options = {
  scenarios: {
    flash_sale_burst: {
      executor: 'per-vu-iterations',
      vus: 500,
      iterations: 1,
      maxDuration: '30s',
    },
  },
};

interface CreateOrderPayload {
  user_id: string;
  sku: string;
  qty: number;
  unit_price: number;
}

export default function (): void {
  const payload: CreateOrderPayload = {
    user_id: `user-${__VU}`,
    sku: SKU,
    qty: 1,
    unit_price: 4990,
  };

  const params = {
    headers: {
      'Content-Type': 'application/json',
      'Idempotency-Key': `k6-${RUN_ID}-vu-${__VU}`,
    },
  };

  const res = http.post(
    `${BASE_URL}/api/v1/orders`,
    JSON.stringify(payload),
    params
  );

  check(res, {
    'status is 202 Accepted': (r) => r.status === 202,
  });
}
