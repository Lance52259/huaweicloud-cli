# ListDssPools

获取专属分布式存储池列表，只包括用户开通的SSD专属资源池信息。

- 云服务：DWS（DWS）
- 接口版本：v2
- 请求方式：`GET /v1.0/{{project_id}}/dss-pools`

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
hcloud DWS ListDssPools --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  pools.[N].id
    string    **参数解释**：
    专属分布式存储池名称。
    **取值范围**：
    不涉及。
  pools.[N].name
    string    **参数解释**：
    专属分布式存储池ID。
    **取值范围**：
    不涉及。
  pools.[N].type
    string    **参数解释**：
    专属分布式存储池的存储类型。
    **取值范围**：
    - SSD：超高IO专属分布式存储池。
  pools.[N].project_id
    string    **参数解释**：
    项目ID。获取方法请参见[获取项目ID](dws_02_0011.xml)。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  pools.[N].availability_zone
    string    **参数解释**：
    专属分布式存储池所属可用区。
    **取值范围**：
    不涉及。
  pools.[N].capacity
    integer    **参数解释**：
    申请的专属分布式存储容量，单位TB。
    **取值范围**：
    不涉及。
  pools.[N].status
    string    **参数解释**：
    专属分布式存储池的状态。
    **取值范围**：
    - available：专属分布式存储池处于可用状态。
    - deploying：专属分布式存储池处于正在部署的过程中，不可使用。
    - extending：专属分布式存储池处于正在扩容的过程中，可使用。
  pools.[N].created_at
    string    **参数解释**：
    专属分布式存储池的创建时间。
    **取值范围**：
    时间格式：UTC YYYY-MM-DDTHH:MM:SS
  count
    integer    **参数解释**：
    专属分布式存储池个数。
    **取值范围**：
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 1,
  "pools": [
    {
      "availability_zone": "AZ1",
      "capacity": 1000,
      "created_at": "2014-12-18T15:57:56.299000",
      "id": "c950ee97-587c-4f24-8a74-3367e3da570f",
      "name": "pool-1",
      "project_id": "63d910f2705a487ebe4e1c274748d9e1",
      "status": "available",
      "type": "SSD"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
