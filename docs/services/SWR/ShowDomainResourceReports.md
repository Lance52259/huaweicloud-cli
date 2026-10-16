# ShowDomainResourceReports

获取租户资源统计信息

- 云服务：SWR（SWR）
- 接口版本：v2
- 请求方式：`GET /v2/manage/reports/{{resource_type}}/{{frequency}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --frequency
    required    string    path    频率类型
  --resource_type
    required    string    path    资源类型
```

## 请求示例

```bash
hcloud SWR ShowDomainResourceReports --cli-profile=profileName --frequency=value --resource_type=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  [N].date
    string    时间点
  [N].value
    number    统计值
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
[
  {
    "date": "2024-09-01",
    "value": 0
  },
  {
    "date": "2024-09-02",
    "value": 0
  }
]
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
