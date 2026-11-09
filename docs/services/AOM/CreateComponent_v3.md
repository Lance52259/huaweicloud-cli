# CreateComponent

该接口用于新增组件。

- 云服务：AOM（AOM）
- 接口版本：v3
- 请求方式：`POST /v1/components`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --model_id
    required    string    body    应用Id、子应用Id,id长度不能超过36位，由大小写字母、数字组成
  --model_type
    required    string    body    应用、子应用，取值：APPLICATION、SUB_APPLICATION ，不区分大小写
  --name
    required    string    body    组件名称
  --description
    optional    string    body    组件描述
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud AOM CreateComponent/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud AOM CreateComponent/v3 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "description": "string",
    "model_id": "string",
    "model_type": "string",
    "name": "string"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud AOM CreateComponent/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    string    对象id
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "id": "28c600be47374b9697404b0f58263d1c"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
