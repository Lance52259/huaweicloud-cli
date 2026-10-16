# ShowCustomSyncConfigcustomservice

服务编排同步的配置信息

- 云服务：IDT（IDT）
- 接口版本：v1
- 请求方式：`GET /rdm_{{appName}}_app/services/rdm/basic/api/customservice/syncConfiguration`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
```

## 请求示例

```bash
hcloud IDT ShowCustomSyncConfigcustomservice --cli-profile=profileName
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  name
    string    中文名称
  nameEn
    string    英文名称
  url
    string    用于存要跳转的url数据
  value
    string    配置值
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "name": "string",
  "nameEn": "string",
  "url": "string",
  "value": "string"
}
```

## 常见错误码

该云服务暂无内置错误码数据。
