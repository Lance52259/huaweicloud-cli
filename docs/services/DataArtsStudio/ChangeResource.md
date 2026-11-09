# ChangeResource

规格变更接口

- 云服务：DataArtsStudio（DataArtsStudio）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/change-resource`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --change_mode
    required    integer    body    规格变更类型：10：升配；30：降配；40：续费；60：扩容；70：切换操作系统
  --resource_id
    required    string    body    资源id
  --resource_spec_code
    required    string    body    资源规格编码
  --product_id
    optional    string    body    产品id
  --promotion_info
    optional    string    body    促销信息
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud DataArtsStudio ChangeResource --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DataArtsStudio ChangeResource --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "change_mode": 0,
    "product_id": "string",
    "promotion_info": "string",
    "resource_id": "string",
    "resource_spec_code": "string"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud DataArtsStudio ChangeResource --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例


## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
