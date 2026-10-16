# ShowNameList

查看库名列表

- 云服务：DAS（DAS）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/connections/{{connection_id}}/databases/get-name-list`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --connection_id
    required    string    path    连接ID
  --node_id
    optional    string    query    节点ID
  --node_type
    optional    string    query    节点类型
```

## 请求示例

```bash
hcloud DAS ShowNameList --cli-profile=profileName --project_id=value --connection_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  data.[N]
    array<object>    数据
  total
    integer    列表大小
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data": [
    {}
  ],
  "total": 0
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
