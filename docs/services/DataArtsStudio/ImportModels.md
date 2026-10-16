# ImportModels

导入模型，关系建模，维度建模，码表，业务指标以及流程架构。

- 云服务：DataArtsStudio（DataArtsStudio）
- 接口版本：v1
- 请求方式：`POST /v2/{{project_id}}/design/models/action`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --workspace
    required    string    header    工作空间ID，获取方法请参见[实例ID和工作空间ID](dataartsstudio_02_0350.xml)。
  --X-Language
    optional    string    header    默认值：en-us
    可选，导入导出接口必填，可选值有：zh-cn、en-us，分别表示中文、英文。
  --X-Project-Id
    optional    string    header    项目ID，获取方法请参见[项目ID和账号ID](projectid_accountid.xml)。
    
    多project场景采用AK/SK认证的接口请求，则该字段必选。
  --action-id
    required    string    query    需要执行的动作，根据导入的对象不同而选择不同的导入动作。
    枚举值：
      - import_relation: 导入关系模型：逻辑实体/物理表
      - import_dimension: 导入维度表、事实表
      - import_codetable: 导入码表
      - import_datastandard: 导入数据标准
      - import_bizmetric: 导入业务指标
      - import_bizcatalog: 导入流程架构
      - import_atomic: 导入原子指标
      - import_derivative: 导入衍生指标
      - import_compound: 导入复合指标
      - import_aggregation: 导入汇总表
  --directory_id
    optional    string    query    导入的目录id，在导入码表（import_codetable）和数据标准（import_datastandard）时生效，选填。
  --model_id
    optional    string    query    关系建模的模型ID，在导入模型（import_relation）时必填。
  --skip-exist
    optional    boolean    query    是否需要覆盖更新已有的实体。
  --file
    required    file    formData    导入用的excel文件，大小必须小于4MB，且行数小于3000行。
```

## 请求示例

1. 执行 `hcloud DataArtsStudio ImportModels --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DataArtsStudio ImportModels --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "formData": {
    "file": "path/to/file"
  },
  "path": {
    "project_id": "value"
  },
  "query": {
    "action-id": "value",
    "directory_id": "value",
    "model_id": "value",
    "skip-exist": true
  }
}
```

```bash
hcloud DataArtsStudio ImportModels --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  data.uuid
    string    导入接口返回的唯一标识。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data": {
    "uuid": "fd653968-864b-45f6-9842-2b125d2dbfb9"
  }
}
```
### 错误响应示例（HTTP 400）

```json
{
  "data": {}
}
```
### 错误响应示例（HTTP 401）

```json
{
  "data": {}
}
```
### 错误响应示例（HTTP 403）

```json
{
  "data": {}
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
