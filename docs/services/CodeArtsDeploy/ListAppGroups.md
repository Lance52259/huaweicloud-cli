# ListAppGroups

查询分组列表。

- 云服务：CodeArtsDeploy（CodeArtsDeploy）
- 接口版本：v2
- 请求方式：`GET /v1/projects/{{project_id}}/applications/groups`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
```

## 请求示例

```bash
hcloud CodeArtsDeploy ListAppGroups --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  result.[N].id
    string    分组id
  result.[N].name
    string    分组名称
  result.[N].project_id
    string    项目id
  result.[N].path
    string    分组路径
  result.[N].parent_id
    string    父分组id，首层为null
  result.[N].ordinal
    integer    分组排序字段
  result.[N].create_user_id
    string    分组创建者用户id
  result.[N].last_update_user_id
    string    最近一次更新该分组用户id
  result.[N].count
    integer    该分组应用总数
  status
    string    请求成功失败状态
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "result": [
    {
      "children": [],
      "count": 0,
      "create_user_id": "057842a25b000f6b1fcbc014a9cccccc",
      "id": "55ad749142fc405398aad372a1f9eff1",
      "last_update_user_id": "057842a25b000f6b1fcbc014a9cccccc",
      "name": "group_1",
      "ordinal": 1,
      "parent_id": null,
      "path": "55ad749142fc405398aad372a1f9eff1",
      "project_id": "0a38ce9ba3c740c199a0f872b6163661"
    }
  ],
  "status": "success"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
