# ListSyncRegions

获取可进行镜像同步的区域列表，用户可以将镜像手动或自动同步到此接口返回的区域。

- 云服务：SWR（SWR）
- 接口版本：v2
- 请求方式：`GET /v2/manage/regions`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
```

## 请求示例

```bash
hcloud SWR ListSyncRegions --cli-profile=profileName
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  [N].regionID
    string    区域ID
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
[
  {
    "regionID": "cn-north-4"
  }
]
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
