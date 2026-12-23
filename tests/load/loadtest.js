import http from 'k6/http';
import { check } from 'k6';
import { Counter, Rate } from 'k6/metrics';

// Нагрузочный сценарий по ТЗ: 1000 RPS на ОДИН кошелёк.
//
// Это не 1000 одновременных запросов, а именно постоянная интенсивность:
// k6 поддерживает заданное число итераций в секунду. Если сервис не успевает,
// появятся dropped_iterations - порог ниже не даст тесту «пройти» молча.
//
// Запуск через docker compose:
//   docker compose --env-file config.env --profile testing run --rm k6
//
// Переменные окружения:
//   BASE_URL   (default http://app:8080)
//   WALLET_ID  (обязательна) - кошелёк, предварительно сброшенный setup.sql
//   RATE       (default 1000) - итераций в секунду
//   DURATION   (default 30s)

const BASE_URL = __ENV.BASE_URL || 'http://app:8080';
const WALLET_ID = __ENV.WALLET_ID;
const RATE = Number(__ENV.RATE || 1000);
const DURATION = __ENV.DURATION || '30s';

if (!WALLET_ID) {
  throw new Error('WALLET_ID is required (see tests/load/setup.sql)');
}

// Счётчик успешных операций: после прогона баланс кошелька должен быть
// равен этому числу (каждая успешная итерация - DEPOSIT 1).
const successfulOps = new Counter('successful_ops');
const server5xx = new Rate('server_5xx');

export const options = {
  scenarios: {
    one_wallet: {
      executor: 'constant-arrival-rate',
      rate: RATE,
      timeUnit: '1s',
      duration: DURATION,
      preAllocatedVUs: Number(__ENV.PRE_VUS || 200),
      maxVUs: Number(__ENV.MAX_VUS || 1000),
    },
  },
  thresholds: {
    // Меньше 1% ошибок HTTP.
    http_req_failed: ['rate<0.01'],
    // Цель по ТЗ: p95 < 50 ms.
    http_req_duration: ['p(95)<50'],
    // k6 должен реально отправлять все запросы, а не «догонять» позже.
    dropped_iterations: ['count==0'],
    checks: ['rate>0.99'],
    // Сервер не должен возвращать ошибки HTTP 5xx.
    server_5xx: ['rate==0'],
    // Хотя бы одна успешная операция (защита от пустого прогона).
    successful_ops: ['count>0'],
  },
  summaryTrendStats: ['avg', 'min', 'med', 'p(90)', 'p(95)', 'p(99)', 'max'],
};

export default function () {
  const res = http.post(
    `${BASE_URL}/api/v1/wallet`,
    JSON.stringify({
      walletId: WALLET_ID,
      operationType: 'DEPOSIT',
      amount: 1,
    }),
    {
      headers: { 'Content-Type': 'application/json' },
      tags: { endpoint: 'change_balance' },
    },
  );

  const ok = check(res, {
    'status is 200': (r) => r.status === 200,
    'no 5xx': (r) => r.status < 500,
    'no transport error': (r) => !r.error,
  });

  server5xx.add(res.status >= 500);

  if (ok) {
    successfulOps.add(1);
  }
}

// После прогона печатаем финальный баланс через API - удобно сверить
// с successful_ops и с прямым SELECT из PostgreSQL.
export function teardown() {
  const res = http.get(`${BASE_URL}/api/v1/wallets/${WALLET_ID}`);
  console.log(`final balance response: status=${res.status} body=${res.body}`);
}
