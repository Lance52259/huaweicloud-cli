# CreateAlgorithm

创建设计项目

- 云服务：OptVerse（OptVerse）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/llm4ad/algorithms`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --lang
    required    string    body    **参数解释**：
    编程语言，包含python，c++，java
    **约束限制**：
    不涉及
    **取值范围**：
    * python： python编程语言。
    * c++:   c++编程语言。
    * java:  java编程语言。
    **默认取值**：
    不涉及
  --name
    required    string    body    **参数解释**：
    算法名称
    **约束限制**：
    不涉及
    **取值范围**：
    长度[0,128]
    **默认取值**：
    不涉及
  --build_command
    optional    string    body    **参数解释**：
    算法构建命令
    **约束限制**：
    不涉及
    **取值范围**：
    长度[0,256]
    **默认取值**：
    不涉及
  --description
    optional    string    body    **参数解释**：
    算法描述。
    **约束限制**：
    不涉及
    **取值范围**：
    长度[0,32768]
    **默认取值**：
    不涉及
  --env
    optional    string    body    **参数解释**：
    算法预处理命令，bash脚本，python为pip install等预处理过程。
    **约束限制**：
    不涉及
    **取值范围**：
    长度[0,256]
    **默认取值**：
    不涉及
```

## 请求示例

1. 执行 `hcloud OptVerse CreateAlgorithm/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud OptVerse CreateAlgorithm/v1 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "build_command": "value",
    "description": "value",
    "env": "value",
    "lang": "value",
    "name": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud OptVerse CreateAlgorithm/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  meta_info.cost_time
    integer    **参数解释**：
    请求用时。
    **约束限制**：
    不涉及
    **取值范围**：
    取值范围[0,9999999999999]。
    **默认取值**：
    不涉及
  meta_info.current_time
    integer    **参数解释**：
    请求结束时间。
    **约束限制**：
    不涉及
    **取值范围**：
    取值范围[0,9999999999999]。
    **默认取值**：
    不涉及
  payload.list.[N]
    array<object>    **参数解释**：
    返回信息列表中单个元素。
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及
  payload.page_info.offset
    integer    **参数解释**：
    偏移量。
    **约束限制**：
    不涉及
    **取值范围**：
    取值范围[0,100000000]。
    **默认取值**：
    不涉及
  payload.page_info.page_size
    integer    **参数解释**：
    每条页数。
    **约束限制**：
    不涉及
    **取值范围**：
    取值范围[0,10000]。
    **默认取值**：
    不涉及
  payload.page_info.total
    integer    **参数解释**：
    总条目数。
    **约束限制**：
    不涉及
    **取值范围**：
    取值范围[0,100000000]。
    **默认取值**：
    不涉及
  payload.item
    string    **参数解释**：
    返回对象信息。
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "meta_info": {
    "current_time": 1773031853283
  },
  "payload": {
    "item": "f3fefbcc-dd5e-444f-8b9a-8ee23ab16a79"
  }
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "eihealth.01000007",
  "error_msg": "Invalid parameter: algorithm name '测试1' already exists."
}
```
### 错误响应示例（HTTP 500）

```json
{}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
