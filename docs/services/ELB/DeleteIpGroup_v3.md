# DeleteIpGroup

删除IP地址组。已关联监听器的IP地址组无法直接删除，需要先解除关联关系。[荷兰region不支持IP地址组功能，请勿使用。](tag:dt)

- 云服务：ELB（ELB）
- 接口版本：v3
- 请求方式：`DELETE /v3/{{project_id}}/elb/ipgroups/{{ipgroup_id}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --ipgroup_id
    required    string    path    **参数解释**：IP地址组的ID。
```

## 请求示例

```bash
hcloud ELB DeleteIpGroup/v3 --cli-profile=profileName --project_id=value --ipgroup_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例


## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
