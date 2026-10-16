# ShowMaintainWindows

查询维护时间窗开始时间和结束时间。

- 云服务：RabbitMQ（RabbitMQ）
- 接口版本：v2
- 请求方式：`GET /v2/instances/maintain-windows`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
```

## 请求示例

```bash
hcloud RabbitMQ ShowMaintainWindows --cli-profile=profileName
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  maintain_windows.[N].default
    boolean    是否为默认时间段。
  maintain_windows.[N].end
    string    维护时间窗结束时间。
  maintain_windows.[N].begin
    string    维护时间窗开始时间。
  maintain_windows.[N].seq
    integer    序号。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "maintain_windows": [
    {
      "begin": "22",
      "default": false,
      "end": "02",
      "seq": 1
    },
    {
      "begin": "02",
      "default": true,
      "end": "06",
      "seq": 2
    },
    {
      "begin": "06",
      "default": false,
      "end": "10",
      "seq": 3
    },
    {
      "begin": "10",
      "default": false,
      "end": "14",
      "seq": 4
    },
    {
      "begin": "14",
      "default": false,
      "end": "18",
      "seq": 5
    },
    {
      "begin": "18",
      "default": false,
      "end": "22",
      "seq": 6
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
