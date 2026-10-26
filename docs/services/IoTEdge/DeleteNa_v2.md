# DeleteNa

删除北向NA信息，如果有边缘节点已分配该NA信息，会通知到边缘节点

- 云服务：IoTEdge（IoTEdge）
- 接口版本：v2
- 请求方式：`DELETE /v2/{{project_id}}/nas/{{na_id}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --na_id
    required    string    path    北向数据接收端点ID
```

## 请求示例

```bash
hcloud IoTEdge DeleteNa/v2 --cli-profile=profileName --project_id=value --na_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例


## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
