# ShowMeterUnit

查询计量单元信息。

- 云服务：ManageOneSCHCS（ManageOneSCHCS）
- 接口版本：v1
- 请求方式：`GET /rest/metering/v3.0/metering-unit`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --x-language
    optional    string    header    语言信息。
  --domain_id
    required    string    query    租户ID。
  --unit_name
    optional    string    query    计量单元名称。
```

## 请求示例

```bash
hcloud ManageOneSCHCS ShowMeterUnit --cli-profile=profileName --domain_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "meter_units": [
    {
      "condition": null,
      "domain_id": "eed1a6f5659e488cabc3af267667cb3a",
      "id": "d1a60eef-a35d-4967-a5da-1a29d9b8c014",
      "sort_no": 3,
      "unit_name": "test",
      "upper_id": "b51be9c8-1f84-4e9f-957a-3224db58ebfe"
    }
  ]
}
```

## 常见错误码

该云服务暂无内置错误码数据。
