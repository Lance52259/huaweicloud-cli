# DeleteDesignLatestApproval

当已发布的实体被编辑时，其会生成下展，该接口用于删除实体的下展信息。

- 云服务：DataArtsStudio（DataArtsStudio）
- 接口版本：v1
- 请求方式：`DELETE /v2/{{project_id}}/design/approvals/business/{{biz_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --workspace
    required    string    header    工作空间ID，获取方法请参见[实例ID和工作空间ID](dataartsstudio_02_0350.xml)。
  --X-Project-Id
    optional    string    header    项目ID，获取方法请参见[项目ID和账号ID](projectid_accountid.xml)。
    
    多project场景采用AK/SK认证的接口请求，则该字段必选。
  --biz_id
    required    string    path    待删除下展的实体ID，ID字符串。
  --biz_type
    required    string    query    待删除下展的实体类型。
    枚举值：
      - ATOMIC_INDEX: 原子指标
      - DERIVATIVE_INDEX: 衍生指标
      - DIMENSION: 维度
      - FACT_LOGIC_TABLE: 事实表
      - TABLE_MODEL: 关系建模：逻辑实体/物理表
      - STANDARD_ELEMENT: 数据标准
      - AGGREGATION_LOGIC_TABLE: 汇总表
      - CODE_TABLE: 码表
      - BIZ_METRIC: 业务指标
      - COMPOUND_METRIC: 复合指标
```

## 请求示例

1. 执行 `hcloud DataArtsStudio DeleteDesignLatestApproval --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DataArtsStudio DeleteDesignLatestApproval --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "biz_id": "value",
    "project_id": "value"
  },
  "query": {
    "biz_type": "value"
  }
}
```

```bash
hcloud DataArtsStudio DeleteDesignLatestApproval --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  data.value
    integer    成功删除的对象个数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data": {
    "value": 1
  }
}
```
### 错误响应示例（HTTP 400）

```json
{
  "data": {},
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "data": {},
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "data": {},
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
