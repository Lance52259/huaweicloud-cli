# ListInstances

查询用户已开通产品实例列表

- 云服务：DataArtsInsight（DataArtsInsight）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/instances`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Workspace-Id
    required    string    header    工作空间ID，即控制台的项目ID。
  --limit
    optional    integer    query    返回条目数。不传该参数时，默认查询前10条信息。 取值范围：[0,1000] 默认值：10
  --offset
    optional    integer    query    返回条目的起始offset。 取值范围：[0,1000] 默认值：0
  --sort_dir
    optional    string    query    排序类型 asc desc
  --sort_key
    optional    string    query    排序字段
```

## 请求示例

1. 执行 `hcloud DataArtsInsight ListInstances --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DataArtsInsight ListInstances --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1,
    "sort_dir": "value",
    "sort_key": "value"
  }
}
```

```bash
hcloud DataArtsInsight ListInstances --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  count
    integer    数量
  page_data.[N].project_id
    string    项目id
  page_data.[N].region_id
    string    RegionId
  page_data.[N].order_id
    string    订单ID
  page_data.[N].instance_id
    string    产品实例ID
  page_data.[N].instance_name
    string    产品实例名称
  page_data.[N].resource_spec_code
    string    产品规格
  page_data.[N].order_type
    string    订单类型；ON_DEMAND：按需；PERIOD：包周期
  page_data.[N].status
    integer    实例状态；1：未生效；2: 生效中；
    3: 已删除=退订；// 4：保留期=冻结；5：宽限期
  page_data.[N].domain_id
    string    DomainId
  page_data.[N].eps_id
    string    所属企业项目ID
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 1,
  "page_data": [
    {
      "create_date": 1691142604761,
      "create_user": "ei_dlv_l00456193_01",
      "domain_id": "d22f8acf3c90428fb22606b64dc76823",
      "eps_id": "0",
      "instance_id": "4e7a0d9517314ebbbe17258a9640c05f",
      "instance_name": "KooSight-4e7a0d9517314ebbbe17258a9640c05f",
      "instance_spec_code": "DataArtsInsight.unit.enterprise.user",
      "order_id": "4e7a0d9517314ebbbe17258a9640c05f",
      "order_type": "ON_DEMAND",
      "project_id": "9c3043ab4dac4055888643b331a0b227",
      "region_id": "cn-north-7",
      "status": 2
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
