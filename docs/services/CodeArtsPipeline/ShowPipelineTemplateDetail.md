# ShowPipelineTemplateDetail

查询模板详情

- 云服务：CodeArtsPipeline（CodeArtsPipeline）
- 接口版本：v2
- 请求方式：`GET /v5/{{tenant_id}}/api/pipeline-templates/{{template_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --template_id
    required    string    path    模板ID
  --tenant_id
    required    string    path    租户ID
```

## 请求示例

```bash
hcloud CodeArtsPipeline ShowPipelineTemplateDetail --cli-profile=profileName --template_id=value --tenant_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "create_time": 1673495851000,
  "creator_id": "5ffd41c9df9d4506862ce27e209bb106",
  "definition": "{\"stages\":[{\"name\":\"阶段_1\",\"sequence\":\"0\",\"jobs\":[{\"stage_id\":1673495831907,\"identifier\":\"16734958501367554c26c-561b-4831-a906-e88316c8e674\",\"name\":\"新建任务\",\"depends_on\":[],\"timeout\":\"\",\"timeout_unit\":\"\",\"steps\":[],\"exec_type\":\"AGENTLESS_JOB\",\"sequence\":0}],\"identifier\":\"0\",\"pre\":[{\"task\":\"official_devcloud_autoTrigger\",\"sequence\":0}],\"post\":null,\"depends_on\":[],\"run_always\":false}]}",
  "description": "",
  "domain_id": "70ffec613024477bbaf266128bd9778d",
  "icon": null,
  "id": "deb18013bb6c4659b160b15fd7468644",
  "is_collect": null,
  "is_show_source": true,
  "is_system": false,
  "language": "none",
  "manifest_version": "3.0",
  "name": "新建流水线模板-20230112115711",
  "region": "cn-north-5",
  "update_time": 1673495851000,
  "updater_id": "5ffd41c9df9d4506862ce27e209bb106",
  "variables": []
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
