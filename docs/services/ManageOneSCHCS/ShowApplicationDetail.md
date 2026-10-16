# ShowApplicationDetail

查询单个应用详情。

- 云服务：ManageOneSCHCS（ManageOneSCHCS）
- 接口版本：v1
- 请求方式：`GET /rest/application/v3.0/applications/{{id}}`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --id
    required    string    path    应用ID。
```

## 请求示例

```bash
hcloud ManageOneSCHCS ShowApplicationDetail --cli-profile=profileName --id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "comment": "approved",
  "creator": "B",
  "descriptions": "9e5466bsdfsdf89sdfsdf3sdfsdf7cea3e637503",
  "id": "2354353254345",
  "inCharger": "A",
  "inCharger_infos": [
    {
      "description": "xxx",
      "email": "xxx@example.com",
      "name": "xxx",
      "phone": "xx-xxxx"
    },
    {
      "description": "xxx",
      "email": "xx@example.com",
      "name": "xxx1",
      "phone": "xx-xxx"
    }
  ],
  "inchargerDescription": "xxx",
  "inchargerEmail": "xxxx@example.com",
  "inchargerPhone": "xxx",
  "name": "application_1",
  "portal": [
    {
      "description": "管理控制台2",
      "name": "云环境"
    },
    {
      "description": "管理控制台（ABC）1",
      "name": "本地环境"
    }
  ],
  "projectName": "project_1",
  "status": "online",
  "supporter": "C",
  "supporterDescription": "xxx",
  "supporterEmail": "xxx@example.com",
  "supporterPhone": "xxx",
  "supporter_infos": [
    {
      "description": "xxx",
      "email": "xxx@example.com",
      "name": "xxx",
      "phone": "xx-xxx"
    },
    {
      "description": "xxx",
      "email": "xxx@example.com",
      "name": "xxxx2",
      "phone": "xxx-xxxx"
    }
  ],
  "typeName": "bigDataApplication",
  "vdcName": "vdc_1",
  "version": "v3.0"
}
```

## 常见错误码

该云服务暂无内置错误码数据。
