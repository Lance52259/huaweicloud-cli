# ShowStackDetail

查询实例详情。

- 云服务：ManageOneSCHCS（ManageOneSCHCS）
- 接口版本：v1
- 请求方式：`GET /rest/vapp/v3.1/projects/{{project_id}}/stacks/{{stack_id}}`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --stack_id
    required    string    path    实例ID。
  --hot_stack_id
    optional    string    query    资源实例ID。流程编排中嵌套的资源组件产生的资源实例ID。
```

## 请求示例

```bash
hcloud ManageOneSCHCS ShowStackDetail --cli-profile=profileName --project_id=value --stack_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "action": "CREATE",
  "create_time": "2018-04-13 17:08:14",
  "create_user_id": "d3913a5eb0994bd3ba4dc13a06ab8899",
  "disable_rollback": true,
  "entity_id": "390274a7-2f59-4aed-b2b0-2150ffcabf1c",
  "has_autoscaling": false,
  "id": "390274a7-2f59-4aed-b2b0-2150ffcabf1c",
  "name": "stack_19f2",
  "outputs": [
    {
      "description": "string",
      "downNum": 0,
      "isKeyPair": false,
      "key": "string",
      "supportDownload": false,
      "value": "string"
    }
  ],
  "parameters": [
    {
      "extend": "",
      "hidden": true,
      "name": "名称",
      "type": "string",
      "value": "name"
    }
  ],
  "region_id": "sa_fb_1",
  "retry": true,
  "service_type": "service-123456",
  "status": "COMPLETE",
  "template_body": "Base64 encode template body",
  "template_id": "555de93c-dcf2-41e8-92e3-6ca9d8d47309",
  "template_type": "HOT",
  "vapp_type": "Order"
}
```

## 常见错误码

该云服务暂无内置错误码数据。
