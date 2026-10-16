# ChangeQuotaNew

修改配额

- 云服务：DAS（DAS）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/clouddba/change-quota`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --open_num
    optional    integer    body    修改配额的数量
```

## 请求示例

```bash
hcloud DAS ChangeQuotaNew --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  instances.[N].id
    string    实例ID
  instances.[N].name
    string    实例名称
  instances.[N].status
    string    实例状态
  instances.[N].type
    string    实例类型
  instances.[N].enterprise_project_id
    string    企业项目ID
  instances.[N].engine_type
    string    数据库引擎类型
  instances.[N].engine_version
    string    实例引擎版本
  instances.[N].port
    string    实例引擎端口
  instances.[N].region
    string    区域
  instances.[N].nodes.[N].id
    string    节点ID
  instances.[N].nodes.[N].name
    string    节点名称
  instances.[N].nodes.[N].status
    string    节点状态
  instances.[N].nodes.[N].role
    string    节点角色
  instances.[N].nodes.[N].private_ip
    string    节点私有IP
  instances.[N].nodes.[N].public_ip
    string    节点公共IP
  instances.[N].nodes.[N].group_id
    string    节点组ID
  instances.[N].nodes.[N].group_name
    string    节点组名称
  instances.[N].network_type
    string    数据库来源类型
  instances.[N].related_instance.[N].id
    string    实例ID
  instances.[N].related_instance.[N].type
    string    实例类型
  instances.[N].related_instance.[N].name
    string    实例名称
  total_count
    integer    总记录数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"string"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
