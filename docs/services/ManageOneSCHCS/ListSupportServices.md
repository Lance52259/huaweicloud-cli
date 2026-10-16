# ListSupportServices

查询当前支持计量的资源类型。

- 云服务：ManageOneSCHCS（ManageOneSCHCS）
- 接口版本：v1
- 请求方式：`GET /rest/metering/v3.0/support-services`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --x-language
    optional    string    header    语言信息。
  --locale
    required    string    query    界面显示的语言类型。取值为：zh_CN（中文）或en_US（英文）。
```

## 请求示例

```bash
hcloud ManageOneSCHCS ListSupportServices --cli-profile=profileName --locale=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "resourceTypeInfos": [
    {
      "resourceType": "hws.service.type.vm",
      "resourceTypeName": "ECS"
    }
  ],
  "total": 1
}
```

## 常见错误码

该云服务暂无内置错误码数据。
