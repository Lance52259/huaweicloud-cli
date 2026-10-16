# ShowAllFlows

查询所有Flow

- 云服务：MSSI（MSSI）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/flows`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --limit
    required    integer    query    每页显示的条目数量，limit大于等于1
  --offset
    required    integer    query    偏移量，表示从此偏移量开始查询， offset大于等于0
  --have_child_flow
    optional    boolean    query    是否包含子流程
  --ids
    optional    string    query    ids
  --name
    optional    string    query    流名称，支持模糊查询
  --type
    optional    string    query    类型
```

## 请求示例

1. 执行 `hcloud MSSI ShowAllFlows --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud MSSI ShowAllFlows --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "have_child_flow": true,
    "ids": "value",
    "limit": 1,
    "name": "value",
    "offset": 1,
    "type": "value"
  }
}
```

```bash
hcloud MSSI ShowAllFlows --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  count
    string    流的数量
  flow_metas.[N].apic_id
    string    发布到apic的api id
  flow_metas.[N].apic_release_status
    string    发布到apic的状态
  flow_metas.[N].apig_url
    string    api流注册到apig的url
  flow_metas.[N].connectors.[N]
    array<object>    连接器
  flow_metas.[N].connectors_latest.[N]
    array<object>    连接器最新版本
  flow_metas.[N].creatd_time
    string    创建时间
  flow_metas.[N].description
    string    流的描述信息
  flow_metas.[N].dev_status
    string    开发状态
  flow_metas.[N].domain_id
    string    租户ID
  flow_metas.[N].enterprise_project_id
    string    企业项目id
  flow_metas.[N].enterprise_project_name
    string    企业项目名称
  flow_metas.[N].extend_configs
    object    流/流模板扩展配置列表
  flow_metas.[N].flow_source_type
    string    流来源： inner: 公共流模板； custom： 我的流模板
  flow_metas.[N].functions
    object    流/流模板函数列表
  flow_metas.[N].graph
    object    流的编排数据(大josn)
  flow_metas.[N].his_transfer_status
    string    -
  flow_metas.[N].icon
    string    logo base64编码
  flow_metas.[N].id
    string    ID
  flow_metas.[N].installed_connector
    string    已部署的connector id
  flow_metas.[N].is_valid
    boolean    -
  flow_metas.[N].label
    string    -
  flow_metas.[N].name
    string    流的名称
  flow_metas.[N].notice_status
    string    -
  flow_metas.[N].project_id
    string    用户项目ID
  flow_metas.[N].schemaVersion
    string    schema版本
  flow_metas.[N].status
    string    流的状态
  flow_metas.[N].steps.[N].{*}
    object    -
  flow_metas.[N].tags.[N].tagKey
    string    标签key
  flow_metas.[N].tags.[N].tagValue
    string    标签value
  flow_metas.[N].template_id
    string    模板ID
  flow_metas.[N].template_name
    string    模板名称
  flow_metas.[N].test_result
    string    测试结果
  flow_metas.[N].type
    string    类型
  flow_metas.[N].updated_time
    string    修改时间
  flow_metas.[N].user_id
    string    账号（所有者）
  flow_metas.[N].version
    string    流的版本号
  flow_metas.[N].webhook
    string    webhook触发url的ID
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": "50",
  "flow_metas": "[]"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "500",
  "error_msg": "failed"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
