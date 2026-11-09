# SaveAsParameterConfigTemplate

实例参数组保存为参数组模板

- 云服务：GaussDBforopenGauss（GaussDBforopenGauss）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/configurations/{{config_id}}/save`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    语言
  --config_id
    required    string    path    参数模板ID。
  --name
    required    string    body    保存参数组模板的名称。
  --description
    optional    string    body    保存参数组模板的描述。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud GaussDBforopenGauss SaveAsParameterConfigTemplate --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GaussDBforopenGauss SaveAsParameterConfigTemplate --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "description": 8.21,
    "name": {
      "failed_login_attempts": "paramTemplate-1015"
    }
  },
  "path": {
    "config_id": "value",
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud GaussDBforopenGauss SaveAsParameterConfigTemplate --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  config_id
    string    参数组模板id。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "config_id": "555a65f55388407b82dee93829667052pr14"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
