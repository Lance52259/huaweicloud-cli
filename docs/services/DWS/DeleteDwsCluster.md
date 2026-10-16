# DeleteDwsCluster

删除集群v2接口。集群删除后将释放此集群的所有资源，包括客户数据。为了安全起见，请在删除集群前为这个集群创建快照。

- 云服务：DWS（DWS）
- 接口版本：v2
- 请求方式：`DELETE /v2/{{project_id}}/clusters/{{cluster_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --cluster_id
    required    string    path    **参数解释**：
    集群ID。获取方法请参见[获取集群ID](dws_02_00068.xml)。
    **约束限制**：
    必须是有效的dws集群ID。
    **取值范围**：
    36位UUID。
    **默认取值**：
    不涉及。
  --keep_last_manual_backup
    optional    string    query    **参数解释**：
    集群需要保留的快照数。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    0
  --release_eip_type
    optional    string    query    **参数解释**：
    集群是否释放弹性公网IP，默认是NO_RELEASE，不释放绑定的弹性公网IP。
    **约束限制**：
    不涉及。
    **取值范围**：
    - NO_RELEASE：不释放绑定的弹性公网IP；
    - RELEASE_BINDING：释放绑定的弹性公网IP；
    
    **默认取值**：
    NO_RELEASE
```

## 请求示例

```bash
hcloud DWS DeleteDwsCluster --cli-profile=profileName --project_id=value --cluster_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 202）字段：

```text
  error_code
    string    **参数解释**：
    错误码。
    **取值范围**：
    不涉及。
  error_msg
    string    **参数解释**：
    错误信息。
    **取值范围**：
    不涉及。
  job_id
    string    **参数解释**：
    任务ID，可用于查询任务进度信息。
    **取值范围**：
    null表示该接口不返回异步任务信息，其它值为异步任务的ID。
```

## 输出示例

### 成功响应示例（HTTP 202）

```json
{
  "job_id": "g6aa82ba1fc9748389b613e8da13e2fe9"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
