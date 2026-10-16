# CreateEastWestFirewall

创建东西向防火墙

- 云服务：CFW（CFW）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/firewall/east-west`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --fw_instance_id
    required    string    query    **参数解释**：
    防火墙ID，可通过[防火墙ID获取方式](cfw_02_0028.xml)获取
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  --enterprise_project_id
    optional    string    query    **参数解释**：
    企业项目ID，用户根据组织规划企业项目，对应的ID为企业项目ID，可通过[如何获取企业项目ID](cfw_02_0027.xml)获取
    **约束限制**：
    用户未开启企业项目时为0
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  --er_id
    required    string    body    **参数解释**：
    出方向关联ER ID,可通过ER服务查询企业路由器列表接口获得，返回值中instances.id即为erid（.表示各对象之间层级的区分）
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  --inspection_cidr
    required    string    body    **参数解释**：
    创建引流VPC时使用的网段
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  --mode
    required    string    body    **参数解释**：
    东西向防火墙模式，填写er
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
```

## 请求示例

1. 执行 `hcloud CFW CreateEastWestFirewall --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CFW CreateEastWestFirewall --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "er_id": "value",
    "inspection_cidr": "value",
    "mode": "value"
  },
  "path": {
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": "value",
    "fw_instance_id": "value"
  }
}
```

```bash
hcloud CFW CreateEastWestFirewall --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  data.id
    string    **参数解释**：
    东西向防护id，对应object_id字段
    **取值范围**：
    不涉及
  data.er.er_id
    string    **参数解释**：
    ER ID，创建东西向防护引用的 ID
    **取值范围**：
    不涉及
  data.er.er_attach_id
    string    **参数解释**：
    企业路由器连接id，该连接用于连接防火墙和企业路由器，此字段可在通过id在ER界面查询指定er后在管理连接界面查询连接，了解连接具体情况。
    **取值范围**：
    不涉及
  data.inspertion_vpc.vpc_id
    string    **参数解释**：
    引流VPC的ID
    **取值范围**：
    不涉及
  data.inspertion_vpc.subnet_ids.[N]
    array<string>    **参数解释**：
    创建的引流VPC的子网ID列表
    **取值范围**：
    不涉及
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data": {
    "er": {
      "er_attach_id": "bd62ddd3-5e20-482b-aefa-9e2940e2b1a9",
      "er_id": "f0f5275a-40aa-4d1e-ac78-2550f7818d43"
    },
    "id": "acc86ca7-818b-4c3d-8a9a-3915a2b21651",
    "inspertion_vpc": {
      "subnet_ids": [
        "294682a0-1e85-45f5-92c8-e52bee09c204",
        "a86277bb-35d5-4442-bc0b-2e9d4e6a9080",
        "95829240-14e0-47e6-b9e7-2ac228e7b00f"
      ],
      "vpc_id": "00672633-0466-4c35-99ef-5e3f5c813a4b"
    }
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
