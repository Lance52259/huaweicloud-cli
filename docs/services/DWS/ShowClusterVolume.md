# ShowClusterVolume

查询租户侧节点磁盘使用情况信息。

- 云服务：DWS（DWS）
- 接口版本：v2
- 请求方式：`GET /v1/{{project_id}}/clusters/{{cluster_id}}/volume`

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
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
```

## 请求示例

```bash
hcloud DWS ShowClusterVolume --cli-profile=profileName --project_id=value --cluster_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  duplicate
    integer    **参数解释**：
    单节点磁盘数量。
    **取值范围**：
    不涉及。
  disk_info_list.[N].percentage
    string    **参数解释**：
    已使用百分比。
    **取值范围**：
    不涉及。
  disk_info_list.[N].id
    string    **参数解释**：
    节点ID。
    **取值范围**：
    不涉及。
  disk_info_list.[N].name
    string    **参数解释**：
    节点名。
    **取值范围**：
    不涉及。
  disk_info_list.[N].disk_capacity
    string    **参数解释**：
    磁盘规格。
    **取值范围**：
    不涉及。
  disk_info_list.[N].disk_used
    string    **参数解释**：
    已使用量。
    **取值范围**：
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "disk_info_list": [
    {
      "disk_capacity": "400",
      "disk_used": "8.74",
      "id": "7240fb6b-c8d9-43da-9177-1540117989b5",
      "name": "dws-cluster-7-dws-cn-cn-3-1",
      "percentage": "2.18"
    },
    {
      "disk_capacity": "400",
      "disk_used": "8.78",
      "id": "af4c33f3-27bd-4a07-90a4-5a0ad2f50a13",
      "name": "dws-cluster-7-dws-cn-cn-2-1",
      "percentage": "2.19"
    },
    {
      "disk_capacity": "400",
      "disk_used": "9.82",
      "id": "d197f4f7-774f-4858-b1e3-ce2319bd59bf",
      "name": "dws-cluster-7-dws-cn-cn-1-1",
      "percentage": "2.45"
    }
  ],
  "duplicate": 2
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
