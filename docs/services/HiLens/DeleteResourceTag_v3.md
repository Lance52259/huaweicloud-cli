# DeleteResourceTag

专业版HiLens控制台标签管理，删除对应资源的标签

- 云服务：HiLens（HiLens）
- 接口版本：v3
- 请求方式：`DELETE /v3/{{project_id}}/{{resource_type}}/{{resource_id}}/tags/{{key}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --key
    required    string    path    标签键，最大长度36个字符。不能为空，只能包含大小写字母，数字，中划线“-”，下划线“_”
  --resource_id
    required    string    path    资源ID，不同资源（节点，部署，配置项，密钥）有不同的资源ID
  --resource_type
    required    string    path    资源类型（节点，部署，配置项，密钥）
```

## 请求示例

```bash
hcloud HiLens DeleteResourceTag/v3 --cli-profile=profileName --project_id=value --key=value --resource_id=value --resource_type=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例


## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
