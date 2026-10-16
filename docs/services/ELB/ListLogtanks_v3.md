# ListLogtanks

查询云日志列表。

- 云服务：ELB（ELB）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/elb/logtanks`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --enterprise_project_id
    optional    array<string>    query    **参数解释**：资源所属的企业项目ID。
    支持多值查询，查询条件格式：*enterprise_project_id=xxx&enterprise_project_id=xxx*。
    
    **约束限制**：
    - 如果enterprise_project_id不传值，默认查询所有企业项目下的资源，鉴权按照细粒度权限鉴权，必须在用户组下分配elb:logtanks:list权限。
    - 如果enterprise_project_id传值，鉴权按照企业项目权限鉴权，分为传入具体eps_id和all_granted_eps两种场景，前者查询指定eps_id的eps下的资源，后者查询的是所有有list权限的eps下的资源。
    
    **取值范围**：不涉及
    
    **默认取值**：不涉及
    
    [不支持该字段，请勿使用。](tag:dt,hcso_dt)
  --id
    optional    array<string>    query    **参数解释**：云日志记录ID。
    支持多值查询，查询条件格式：id=xxx&id=xxx。
    
    **约束限制**：不涉及
    
    **取值范围**：不涉及
    
    **默认取值**：不涉及
  --limit
    optional    integer    query    **参数解释**：每页返回的个数。
    
    **约束限制**：不涉及
    
    **取值范围**：0-2000
    
    **默认取值**：2000
  --loadbalancer_id
    optional    array<string>    query    **参数解释**：负载均衡器ID。
    支持多值查询，查询条件格式：loadbalancer_id=xxx&loadbalancer_id=xxx。
    
    **约束限制**：不涉及
    
    **取值范围**：不涉及
    
    **默认取值**：不涉及
  --log_group_id
    optional    array<string>    query    **参数解释**：云日志分组ID。
    支持多值查询，查询条件格式：log_group_id=xxx&log_group_id=xxx。
    
    **约束限制**：不涉及
    
    **取值范围**：不涉及
    
    **默认取值**：不涉及
  --log_topic_id
    optional    array<string>    query    **参数解释**：云日志主题ID
    支持多值查询，查询条件格式：log_topic_id=xxx&log_topic_id=xxx。
    
    **约束限制**：不涉及
    
    **取值范围**：不涉及
    
    **默认取值**：不涉及
  --marker
    optional    string    query    **参数解释**：上一页最后一条记录的ID。
    
    **约束限制**：
    - 必须与limit一起使用。
    - 不指定时表示查询第一页。
    - 该字段不允许为空或无效的ID。
    
    **取值范围**：不涉及
    
    **默认取值**：不涉及
  --page_reverse
    optional    boolean    query    **参数解释**：是否反向查询。
    
    **约束限制**：
    - 必须与limit一起使用。
    - 当page_reverse=true时，若要查询上一页，marker取值为当前页返回值的previous_marker。
    
    **取值范围**：
    - true：查询上一页。
    - false：查询下一页。
    
    **默认取值**：false
```

## 请求示例

1. 执行 `hcloud ELB ListLogtanks/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ELB ListLogtanks/v3 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": [
      "value1"
    ],
    "id": [
      "value1"
    ],
    "limit": 1,
    "loadbalancer_id": [
      "value1"
    ],
    "log_group_id": [
      "value1"
    ],
    "log_topic_id": [
      "value1"
    ],
    "marker": "value",
    "page_reverse": true
  }
}
```

```bash
hcloud ELB ListLogtanks/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  logtanks.[N].id
    string    **参数解释**：云日志ID。
    
    **取值范围**：不涉及
  logtanks.[N].project_id
    string    **参数解释**：项目ID。获取方式请参见[获取项目ID](elb_fl_0008.xml)。
    
    **取值范围**：长度为32个字符，由小写字母和数字组成。
  logtanks.[N].loadbalancer_id
    string    **参数解释**：负载均衡器ID。
    
    **取值范围**：不涉及
  logtanks.[N].log_group_id
    string    **参数解释**：云日志分组ID。
    
    **取值范围**：不涉及
  logtanks.[N].log_topic_id
    string    **参数解释**：云日志主题ID。
    
    **取值范围**：不涉及
  page_info.previous_marker
    string    **参数解释**：分页查询结果中第一条记录的ID。通常用于配合page_reverse=true查询上一页。
    
    **取值范围**：不涉及
  page_info.next_marker
    string    **参数解释**：分页查询结果中最后一条记录的ID。通常用于查询下一页。
    
    **取值范围**：不涉及
  page_info.current_count
    integer    **参数解释**：当前页返回记录数。
    
    **取值范围**：不涉及
  request_id
    string    **参数解释**：请求ID。
    
    **取值范围**：由数字、小写字母和中划线（-）组成的字符串，自动生成。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "logtanks": [
    {
      "id": "281e8768-94f9-45e9-9f3d-9fe2a122ad67",
      "loadbalancer_id": "995b98d7-6010-4502-a91a-756f399088f8",
      "log_group_id": "7733882e-f7fa-4fb0-a460-0605c48a2280",
      "log_topic_id": "5b9b8370-a1fc-4c59-a509-483a673c8a94",
      "project_id": "060576798a80d5762fafc01a9b5eedc7"
    }
  ],
  "page_info": {
    "current_count": 1,
    "next_marker": "281e8768-94f9-45e9-9f3d-9fe2a122ad67",
    "previous_marker": "281e8768-94f9-45e9-9f3d-9fe2a122ad67"
  },
  "request_id": "5b43d31cd5217ffca57c2c4177e1b1ee"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
