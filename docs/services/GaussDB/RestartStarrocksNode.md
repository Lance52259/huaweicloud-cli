# RestartStarrocksNode

重启StarRocks节点。

- 云服务：GaussDB（GaussDB）
- 接口版本：v3
- 请求方式：`PUT /v3/{{project_id}}/instances/{{starrocks_instance_id}}/starrocks/{{starrocks_node_id}}/restart`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    请求语言类型。默认en-us。
    取值范围：
    - en-us
    - zh-cn
  --starrocks_instance_id
    required    string    path    StarRocks实例ID，严格匹配UUID规则。
  --starrocks_node_id
    required    string    path    StarRocks节点ID
```

## 请求示例

```bash
hcloud GaussDB RestartStarrocksNode --cli-profile=profileName --project_id=value --starrocks_instance_id=value --starrocks_node_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  workflow_id
    string    工作流ID。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "workflow_id": "e1bfd0d1-b8d8-417c-9947-7e2ae0de9745"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "DBS.200082",
  "error_msg": "The available IP addresses in the selected subnet are insufficient."
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "DBS.200082",
  "error_msg": "The available IP addresses in the selected subnet are insufficient."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
