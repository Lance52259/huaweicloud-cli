# ListObsBuckets

查询OBS桶列表

- 云服务：CloudRTC（CloudRTC）
- 接口版本：v2
- 请求方式：`GET /v2/rtc-ops/buckets`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
```

## 请求示例

```bash
hcloud CloudRTC ListObsBuckets/v2 --cli-profile=profileName
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  count
    integer    桶的总数
  buckets.[N].bucket
    string    OBS的bucket名称
  buckets.[N].location
    string    OBS的bucket所在region
  buckets.[N].creation_date
    string    创建时间，格式如：2020/07/16 15:11:55 GMT+08:00
  buckets.[N].is_authorized
    boolean    鉴权
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"string"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
