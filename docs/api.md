# API 文档

所有接口根路径为 `/api/v1`，请求和响应均为 JSON 格式。

## 错误响应

错误响应统一格式：
```json
{
  "error": "错误描述"
}
```

状态码通常使用 400 表示请求参数错误，404 表示资源不存在，409 表示冲突（如重复、状态不允许），500 表示内部错误。

## 1. 登记样品

**POST** `/api/v1/samples`

请求体：
```json
{
  "id": "sample-001",
  "real_code": "REAL-001",
  "name": "龙井",
  "description": "绿茶"
}
```

响应（201 Created）：
```json
{
  "id": "sample-001",
  "real_code": "REAL-001",
  "name": "龙井",
  "description": "绿茶"
}
```

## 2. 创建审评场次

**POST** `/api/v1/sessions`

请求体：
```json
{
  "id": "session-2023-001"
}
```

响应（201 Created）：
```json
{
  "id": "session-2023-001",
  "status": "active"
}
```

## 3. 生成场次盲码

**POST** `/api/v1/sessions/{sessionID}/blinds`

无需请求体。

响应（200 OK）：
```json
{
  "assignments": [
    {
      "sample_id": "sample-001",
      "session_id": "session-2023-001",
      "blind_code": "A1B2C3"
    }
  ]
}
```

## 4. 获取场次样品列表

**GET** `/api/v1/sessions/{sessionID}/samples`

- 场次未结束：不包含 `real_code` 字段。
- 场次已结束：包含 `real_code` 字段。

响应（200 OK）：
```json
{
  "samples": [
    {
      "blind_code": "A1B2C3",
      "name": "龙井"
    }
  ]
}
```

## 5. 提交评分

**POST** `/api/v1/sessions/{sessionID}/scores`

请求体：
```json
{
  "blind_code": "A1B2C3",
  "judge_id": "judge-01",
  "score": 88.5
}
```

响应（201 Created）：
```json
{
  "status": "ok"
}
```

评分范围：0~100（包含边界）。同一评委对同一盲码只能评分一次。

## 6. 结束场次

**POST** `/api/v1/sessions/{sessionID}/end`

响应（200 OK）：
```json
{
  "status": "ended"
}
```

## 7. 获取汇总结果（仅结束后可用）

**GET** `/api/v1/sessions/{sessionID}/results`

响应（200 OK）：
```json
{
  "results": [
    {
      "blind_code": "A1B2C3",
      "real_code": "REAL-001",
      "name": "龙井",
      "avg_score": 88.5,
      "score_count": 2
    }
  ]
}
```

结果按平均分降序排列，平均分相同时按盲码字典序升序排列。
