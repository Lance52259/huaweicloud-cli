# ShowClusterVolumeUsage

查询集群磁盘使用情况

- 云服务：CSS（CSS）
- 接口版本：v1
- 请求方式：`GET /v1.0/{{project_id}}/clusters/{{cluster_id}}/volume`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --cluster_id
    required    string    path    **参数解释**：
    指定更新的集群ID，获取方法请参见获取集群ID。
    **约束限制**：
    不涉及
    **取值范围**：
    获取方法请参见获取集群ID。
    **默认取值**：
    不涉及
```

## 请求示例

```bash
hcloud CSS ShowClusterVolumeUsage/v1 --cli-profile=profileName --project_id=value --cluster_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  [N].diskInfoList.[N].id
    string    **参数解释**：
    节点id。
    **取值范围**：
    不涉及
  [N].diskInfoList.[N].name
    string    **参数解释**：
    节点名称。
    **取值范围**：
    不涉及
  [N].diskInfoList.[N].diskCapacity
    string    **参数解释**：
    节点存储总量。
    **取值范围**：
    不涉及
  [N].diskInfoList.[N].diskUsed
    string    **参数解释**：
    节点已使用存储量。
    **取值范围**：
    不涉及
  [N].diskInfoList.[N].percentage
    string    **参数解释**：
    节点存储使用率。
    **取值范围**：
    不涉及
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "diskInfoList": [
    {
      "diskCapacity": "97.86",
      "diskUsed": "5.05",
      "id": "700915c3-15da-455f-9a6e-8b853b8665ac",
      "name": "css-9062-ess-esn-1-1",
      "percentage": "5.16"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
