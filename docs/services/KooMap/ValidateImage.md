# ValidateImage

校验原始影像文件是否满足匹配规则（全色与多光谱一一对应或全为多光谱）并返回成果影像名称。如果不满足匹配规则，会以报错方式提示用户。

- 云服务：KooMap（KooMap）
- 接口版本：v1
- 请求方式：`POST /v1/kmp-control/tasks/image`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --coordination
    required    string    body    坐标系。
  --data_ids.[N]
    required    array<string>    body    影像文件ID集合。
  --production_level
    required    string    body    处理等级，当前支持以下等级： L2、L3、L4、L5。
  --task_name
    required    string    body    任务名称。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud KooMap ValidateImage --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud KooMap ValidateImage --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "coordination": "string",
    "data_ids": [
      {}
    ],
    "production_level": "string",
    "task_name": "string"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud KooMap ValidateImage --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  [N].name
    string    影像文件名。
  [N].data_id
    string    影像文件ID。
  [N].error_message
    string    错误提示。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
[
  {
    "data_id": null,
    "error_message": null,
    "name": "GF1_20160908_E117.3_N38.9_L2"
  }
]
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务暂无内置错误码数据。
