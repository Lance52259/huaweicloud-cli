# ListInstanceStatus

查询WAF独享引擎状态列表

- 云服务：WAF（WAF）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/premium-waf/instance/status`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --enterprise_project_id
    optional    string    query    **参数解释：**
    您可以通过调用企业项目管理服务（EPS）的查询企业项目列表接口（ListEnterpriseProject）查询企业项目ID。若需要查询当前用户所有企业项目绑定的资源信息，请传参all_granted_eps。
    **约束限制：**
    不涉及
    **取值范围：**
     - 0：代表default企业项目
     - all_granted_eps：代表所有企业项目
     - 其它企业项目ID：长度为36个字符
    **默认取值：**
    0
  --instance_ids
    optional    array<string>    query    **参数解释：**
    模糊查询，独享引擎名称
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  --page
    optional    integer    query    **参数解释：**
    分页查询时，返回第几页数据
    **约束限制：**
    不涉及
    **取值范围：**
    page参数的实际有效范围取决于总数据量和pagesize的取值，不能大于总页数
    **默认取值：**
    1
  --pagesize
    optional    integer    query    **参数解释：**
    分页查询时，每页包含的结果条数
    **约束限制：**
    不涉及
    **取值范围：**
    [0, 总数据量]
    **默认取值：**
    10
  --run_status
    optional    integer    query    **参数解释：**
    实例运行状态
    **约束限制：**
    不涉及
    **取值范围：**
    - 0 创建中
    - 1 运行中
    - 2 删除中
    - 3 已删除
    - 4 创建失败
    - 5 已冻结
    - 6 异常
    - 7 更新中
    - 8 更新失败
    **默认取值：**
    不涉及
```

## 请求示例

1. 执行 `hcloud WAF ListInstanceStatus --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud WAF ListInstanceStatus --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": "value",
    "instance_ids": [
      "value1"
    ],
    "page": 1,
    "pagesize": 1,
    "run_status": 1
  }
}
```

```bash
hcloud WAF ListInstanceStatus --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  purchased
    boolean    是否已购买独享引擎
  total
    integer    总数
  items.[N].id
    string    实例id
  items.[N].instance_name
    string    实例名称
  items.[N].status
    integer    **参数解释：**
    实例计费状态
    **约束限制：**
    不涉及
    **取值范围：**
    - -1 退订
    - 0 正常
    - 1 冻结
    - 2 终止
    - 3 受限
    **默认取值：**
    不涉及
  items.[N].run_status
    integer    **参数解释：**
    实例运行状态
    **约束限制：**
    不涉及
    **取值范围：**
    - 0 创建中
    - 1 运行中
    - 2 删除中
    - 3 已删除
    - 4 创建失败
    - 5 已冻结
    - 6 异常
    - 7 更新中
    - 8 更新失败
    **默认取值：**
    不涉及
  items.[N].access_status
    integer    **参数解释：**
    实例接入状态
    **约束限制：**
    不涉及
    **取值范围：**
    - 0 未接入
    - 1 已接入
    - 2 DNS解析异常
    **默认取值：**
    不涉及
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "items": [
    {
      "access_status": 0,
      "id": "id_a5e73ee6dd7a",
      "instance_name": "instance_name_f436e2bbd146",
      "run_status": 0,
      "status": 0
    }
  ],
  "purchased": true,
  "total": 1
}
```
### 错误响应示例（HTTP 400）

```json
{
  "details": [
    "string"
  ],
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "details": [
    "string"
  ],
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "details": [
    "string"
  ],
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
