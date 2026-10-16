# ListControlPoints

查询流程控制点列表

- 云服务：ManageOneSCHCS（ManageOneSCHCS）
- 接口版本：v1
- 请求方式：`GET /rest/process/v3.0/process-control-point`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --business_id
    optional    string    query    业务ID
  --code
    optional    string    query    编码
  --control_catalog
    optional    string    query    分类
  --domain_id
    optional    string    query    租户ID，仅当使用platform时生效，用于指定查询的domain_id。
  --limit
    optional    string    query    分页查询，每页查询数据条数的最大值，1~50 ，默认值：10。
  --match_type
    optional    string    query    匹配方式，取值：optimums-最优的。没有产品级控制点时返回服务级控制点。
  --name
    optional    string    query    流程控制点的名称。
  --only_valid
    optional    boolean    query    有效数据。仅在关联审批流程时填充关联关系对象。
  --platform
    optional    string    query    分域类型，仅当内部调用api时生效，用于数据分域查询。
  --region_id
    optional    string    query    区域ID
  --service_type
    optional    string    query    业务类型
  --start
    optional    string    query    分页查询，起始值，0~1000000，默认值：0。
  --vdc_id
    optional    string    query    VDC ID，仅当使用platform时生效，用于指定查询的vdc_id。
```

## 请求示例

1. 执行 `hcloud ManageOneSCHCS ListControlPoints --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneSCHCS ListControlPoints --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "query": {
    "business_id": "value",
    "code": "value",
    "control_catalog": "value",
    "domain_id": "value",
    "limit": "value",
    "match_type": "value",
    "name": "value",
    "only_valid": true,
    "platform": "value",
    "region_id": "value",
    "service_type": "value",
    "start": "value",
    "vdc_id": "value"
  }
}
```

```bash
hcloud ManageOneSCHCS ListControlPoints --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "process_control_points": [
    {
      "business_id": "xxxx",
      "code": "apply_ecs",
      "control_catalog": "Service Application",
      "id": "xxx",
      "name": "{\"zh_cn\":\"申请弹性云服务器\",\"en_us\":\"Apply ECS\"}",
      "region_id": "xxxx",
      "relationship": {
        "business_id": "xxxx",
        "create_time": 189223312113100,
        "creator_id": "xxxx",
        "description": "xxxxx",
        "domain_id": "xxxx",
        "id": "xxxxxxxxxx",
        "modified_by": "xxxx",
        "modify_time": 189223312113100,
        "platform": "tenant",
        "priority": 100,
        "process_id": "xxxx",
        "process_name": "xxxx",
        "status": "enabled",
        "vdc_id": "xxxxx"
      },
      "scopes": [],
      "service_type": "ecs",
      "status": "enabled",
      "tenant_config": true,
      "visibility": "all"
    },
    {
      "business_id": "xxxxxxxx",
      "code": "apply_ecs",
      "control_catalog": "Service Application",
      "id": "xxx",
      "name": "{\"zh_cn\":\"申请弹性云服务器\",\"en_us\":\"Apply ECS\"}",
      "region_id": "xxxxxxxx",
      "relationship": null,
      "scopes": [],
      "service_type": "ecs",
      "status": "disabled",
      "tenant_config": true,
      "visibility": "partially"
    }
  ],
  "total": 2
}
```

## 常见错误码

该云服务暂无内置错误码数据。
