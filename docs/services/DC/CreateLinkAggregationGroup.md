# CreateLinkAggregationGroup

创建链路聚合组实例，在创建之前需要申请物理连接资源

- 云服务：DC（DC）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/dcaas/link-aggregation-groups`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --link_aggregation_group.admin_state_up
    optional    boolean    body    链路聚合组的管理状态
  --link_aggregation_group.description
    optional    string    body    链路聚合组的描述信息
  --link_aggregation_group.direct_connect_ids.[N]
    optional    array<string>    body    添加到链路聚合组物理连接的ID列表
  --link_aggregation_group.enterprise_project_id
    optional    string    body    链路聚合组归属的企业项目ID
  --link_aggregation_group.ies_id
    optional    string    body    链路聚合组归属的CloudPond站点的ID，非CloudPond站点ID不指定该参数
  --link_aggregation_group.min_up_num
    optional    integer    body    链路聚合组的活动的链路数的下限阈值，当前活动物理连接链路数目小于下限阈值时，链路聚合组的状态转为Down
  --link_aggregation_group.name
    optional    string    body    链路聚合组的名字
  --link_aggregation_group.region_id
    optional    string    body    链路聚合组归属的区域ID
  --link_aggregation_group.tags.[N].key
    optional    string    body    标签键，取值可以包含任意语种字母、数字、空格，以及_.:=+-@特殊字符，但首尾不能含有空格，不能以_sys_开头。
  --link_aggregation_group.tags.[N].value
    optional    string    body    标签值，格式为取值可以包含任意语种字母、数字、空格，以及_.:/=+-@特殊字符。
  --link_aggregation_group.tenant_id
    optional    string    body    归属的租户的项目ID
  --link_aggregation_group.work_mode
    optional    string    body    链路聚合组的协商模式,如果选择Manual，则对端需配置为手工负载模式，如果选择Static，两端通过LACP协议协商
```

## 请求示例

1. 执行 `hcloud DC CreateLinkAggregationGroup --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DC CreateLinkAggregationGroup --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "link_aggregation_group": {
      "admin_state_up": true,
      "description": "value",
      "direct_connect_ids": [
        {}
      ],
      "enterprise_project_id": "value",
      "ies_id": "value",
      "min_up_num": 1,
      "name": "value",
      "region_id": "value",
      "tags": [
        {
          "key": "value",
          "value": "value"
        }
      ],
      "tenant_id": "value",
      "work_mode": "value"
    }
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud DC CreateLinkAggregationGroup --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "link_aggregation_group": {
    "admin_state_up": null,
    "apply_time": "2023-06-14T07:29:25.000Z",
    "create_time": "2023-06-14T07:29:25.000Z",
    "description": "to idc1",
    "device_id": "26.151.63.100",
    "enterprise_project_id": 0,
    "id": "a7c5ce8a-62a8-433e-94af-d1894effce59",
    "min_up_num": 1,
    "name": "Lag01-02",
    "public_border_group": null,
    "status": "DOWN",
    "tenant_id": "ed28c294165741faaeccab26913122a1",
    "work_mode": "Static"
  },
  "request_id": "9a4f4dfc4fb2fc101e65bba07d908535"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
