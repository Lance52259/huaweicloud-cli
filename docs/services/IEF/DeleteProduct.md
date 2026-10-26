# DeleteProduct

删除批量节点注册作业。接口调用成功后，与该批量注册任务关联的批量注册凭证将会失效

- 云服务：IEF（IEF）
- 接口版本：v1
- 请求方式：`DELETE /v2/{{project_id}}/productmgr/products/{{product_id}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --ief-instance-id
    optional    string    header    铂金版实例ID，专业版实例为空值
  --product_id
    required    string    path    批量节点注册作业ID
```

## 请求示例

```bash
hcloud IEF DeleteProduct --cli-profile=profileName --project_id=value --product_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例


## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
