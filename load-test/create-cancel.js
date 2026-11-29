import http from 'k6/http';
import { Rate } from 'k6/metrics';
import exec from 'k6/execution';

// BASE_URL and API_KEY come from load-test/.env. Run from the repo root:
//   (set -a; . load-test/.env; k6 run load-test/create-cancel.js)
// Defaults to 20 VUs sharing 500 iterations. For the upper end of the range:
//   (set -a; . load-test/.env; k6 run -e VUS=50 -e ITERATIONS=1000 load-test/create-cancel.js)
const apiKey = __ENV.API_KEY;
const baseUrl = (__ENV.BASE_URL || '').replace(/\/$/, '');
if (!apiKey || !baseUrl) {
  throw new Error('Set BASE_URL and API_KEY in load-test/.env');
}
const seller = __ENV.SELLER || '0x60D7dD3b4248D53Abba8DA999B22023656A2E4B3';
const paymentToken = __ENV.PAYMENT_TOKEN || 'ETH';
const createSuccess = new Rate('create_success');
const cancelSuccess = new Rate('cancel_success');

export const options = {
  scenarios: {
    create_cancel: {
      executor: 'shared-iterations',
      vus: Number(__ENV.VUS || 20),
      iterations: Number(__ENV.ITERATIONS || 500),
      maxDuration: __ENV.MAX_DURATION || '10m',
    },
  },
  thresholds: {
    create_success: ['rate>=0.95'],
    cancel_success: ['rate>=0.95'],
  },
};

export default function () {
  const orderId = `load-${Date.now()}-${exec.vu.idInTest}-${exec.scenario.iterationInTest}`;
  const headers = {
    'Content-Type': 'application/json',
    'X-API-KEY': apiKey,
  };

  const createResponse = http.post(
    `${baseUrl}/v1/invoices`,
    JSON.stringify({
      invoices: [{
        orderId,
        seller,
        price: 10000,
        escrowHoldPeriod: 180,
        currency: 'USD',
      }],
      paymentTokens: [paymentToken],
    }),
    { headers, tags: { operation: 'create' }, timeout: '60s' },
  );

  let invoiceId;
  if (createResponse.status === 200) {
    try {
      invoiceId = createResponse.json().invoices?.[orderId]?.invoiceId;
    } catch (_) {
      // An invalid create response counts as a failed iteration.
    }
  }

  const created = Boolean(invoiceId);
  createSuccess.add(created);
  if (!created) {
    cancelSuccess.add(false);
    return;
  }

  const cancelResponse = http.post(
    `${baseUrl}/v1/invoices/${encodeURIComponent(invoiceId)}/cancel`,
    null,
    { headers, tags: { operation: 'cancel' }, timeout: '60s' },
  );
  cancelSuccess.add(cancelResponse.status === 200);
}
