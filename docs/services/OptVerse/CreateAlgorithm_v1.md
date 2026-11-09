# CreateAlgorithm

创建设计项目

- 云服务：OptVerse（OptVerse）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/llm4ad/algorithms`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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

1. **获取操作参数JSON骨架**

执行 `hcloud OptVerse CreateAlgorithm/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud OptVerse CreateAlgorithm/v1 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "build_command": "string",
    "description": "string",
    "env": "string",
    "lang": "c++",
    "name": "string"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud OptVerse CreateAlgorithm/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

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
