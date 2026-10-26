# DeleteResourceGroup

删除一条资源分组。

- 云服务：CES（CES）
- 接口版本：v1
- 请求方式：`DELETE /V1.0/{{project_id}}/resource-groups/{{group_id}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --group_id
    required    string    path    **参数解释**
    资源分组ID。
    **约束限制**
    不涉及。
    **取值范围**
    以"rg"开头，后面跟着22个字母或数字。
    **默认取值**
    不涉及。
```

## 请求示例

```bash
hcloud CES DeleteResourceGroup/v1 --cli-profile=profileName --project_id=value --group_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例


## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
