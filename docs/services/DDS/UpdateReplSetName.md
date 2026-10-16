# UpdateReplSetName

修改数据库复制集名称

- 云服务：DDS（DDS）
- 接口版本：v3
- 请求方式：`PUT /v3/{{project_id}}/instances/{{instance_id}}/replica-set/name`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    实例ID，可以调用“[查询实例列表和详情](x-wc://file=zh-cn_topic_0000001369935045.xml)”接口获取。如果未申请实例，可以调用“[创建实例](x-wc://file=zh-cn_topic_0000001369734929.xml)”接口创建。
  --name
    required    string    body    连接地址复制集名称：实例高可用连接地址的唯一标识。该参数可以将读请求发送到副本集实例的所有节点。副本集中的所有主机必须具有相同的集名称。字符限制：大小写字母，数字，下划线组合，字母为首，长度限制在3-128
```

## 请求示例

```bash
hcloud DDS UpdateReplSetName --cli-profile=profileName --project_id=value --instance_id=value --name=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 202）字段：

```text
  job_id
    string    任务流ID
```

## 输出示例

### 成功响应示例（HTTP 202）

```json
{
  "job_id": " 6ad4eb1f-73bd-4876-aa31-aa9a1e41c4bc"
}
```
### 错误响应示例（HTTP 406）

```json
{
  "error_code": "DBS.280328",
  "error_msg": "当前实例不允许此操作"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
