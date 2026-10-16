# ListVariableGroups

查询参数组列表

- 云服务：CodeArtsPipeline（CodeArtsPipeline）
- 接口版本：v2
- 请求方式：`POST /v5/{{project_id}}/api/pipeline/variable/group/list`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --limit
    optional    integer    body    单页条数
  --name
    optional    string    body    名称模糊查询
  --offset
    optional    integer    body    偏移量
```

## 请求示例

```bash
hcloud CodeArtsPipeline ListVariableGroups --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "limit": 5,
  "offset": 0,
  "pipeline_variable_groups": [
    {
      "create_time": 1718957748000,
      "creator_id": "05d8ca972f114765a8984795a8aa4d41",
      "creator_name": "north-5",
      "description": "",
      "domain_id": "4b267c81b33648d982e5c2067e4c77b9",
      "id": "e9b95653dd854146b9ff48d33c2d9d66",
      "name": 121212,
      "project_id": "e2e18230a85d4d6ab0b56cb6d2246c18",
      "related_pipelines": [
        {
          "id": "0747d5a7099e45f69dc1d099945909a9",
          "name": "cloudtest"
        }
      ],
      "update_time": 1718958969000,
      "updater_id": "05d8ca972f114765a8984795a8aa4d41",
      "updater_name": "north-5",
      "variables": [
        {
          "description": "",
          "is_secret": false,
          "name": "var1",
          "sequence": 1,
          "type": "string",
          "value": "value1"
        }
      ]
    }
  ],
  "total": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
