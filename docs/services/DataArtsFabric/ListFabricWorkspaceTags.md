# ListFabricWorkspaceTags

查询资源标签

- 云服务：DataArtsFabric（DataArtsFabric）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/fabric-workspace/{{workspace_id}}/tags`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --workspace_id
    required    string    path    Workspace的ID
  --limit
    optional    integer    query    查询记录数默认为1000，limit最多为1000,不能为负数，最小值为1
  --offset
    optional    integer    query    偏移量，表示从此偏移量开始查询， offset大于等于0，默认为0。
```

## 请求示例

```bash
hcloud DataArtsFabric ListFabricWorkspaceTags --cli-profile=profileName --project_id=value --workspace_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  sys_tags
    array    系统标签列表。
  sys_tags.key
    string    键，固定值。
  sys_tags.value
    string    企业项目ID。
  tags
    array    资源标签列表
  tags.key
    string    键
  tags.value
    string    值
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "sys_tags": [
    {
      "key": "_sys_enterprise_project_id",
      "value": "01049549-82cd-4b2b-9733-ddb94350c125"
    }
  ],
  "tags": [
    {
      "key": "key1",
      "value": "value1"
    }
  ]
}
```

## 常见错误码

该云服务暂无内置错误码数据。
