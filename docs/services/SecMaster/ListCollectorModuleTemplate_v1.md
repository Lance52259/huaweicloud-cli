# ListCollectorModuleTemplate

列出采集模块

- 云服务：SecMaster（SecMaster）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/workspaces/{{workspace_id}}/collector/module-templates`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --workspace_id
    required    string    path    工作空间ID
  --parser_type
    optional    string    query    **参数解释**:
    解析类型
    - FILTER 过滤
    - INPUT 输入
    - OUTPUT 输出
    
    **约束限制**
    不涉及
    **取值范围**:
    - FILTER
    - INPUT
    - OUTPUT
    
    **默认值**
    不涉及
```

## 请求示例

```bash
hcloud SecMaster ListCollectorModuleTemplate/v1 --cli-profile=profileName --project_id=value --workspace_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  common.[N].description
    string    描述信息
  common.[N].name
    string    模板名称
  common.[N].template_id
    string    UUID
  common.[N].title
    string    名称
  list.[N].description
    string    描述信息
  list.[N].name
    string    模板名称
  list.[N].template_id
    string    UUID
  list.[N].title
    string    名称
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "common": [],
  "list": [
    {
      "description": "TCP",
      "name": "tcp",
      "template_id": "d51164ad-40a4-4b26-9b9d-d454da34adec",
      "title": "Tcp input"
    },
    {
      "description": "UDP",
      "name": "udp",
      "template_id": "f3f6b4d7-4109-4a0c-aa1e-d07b061c1f14",
      "title": "UDP input"
    },
    {
      "description": "OBS",
      "name": "s3",
      "template_id": "f803edfa-b3b7-4755-843c-91244c8a821b",
      "title": "Obs input"
    },
    {
      "description": "Kafka",
      "name": "kafka",
      "template_id": "a65edef3-2979-42cf-b275-ea53ce89168f",
      "title": "Kafka input"
    },
    {
      "description": "SecMaster",
      "name": "pulsar",
      "template_id": "f7a38175-378c-479e-94aa-2e3ddc416111",
      "title": "Pipe input"
    },
    {
      "description": "Elasticsearch",
      "name": "elasticsearch",
      "template_id": "e56f8c4b-f967-de54-3aae-ca347aa46848",
      "title": "CSS input"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
