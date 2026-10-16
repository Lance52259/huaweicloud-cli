# ListPermissionConfig

获取数据集权限配置信息

- 云服务：DataArtsInsight（DataArtsInsight）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/datasets/{{dataset_id}}/permission-config`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Workspace-Id
    required    string    header    工作空间ID，即控制台的项目ID。
  --dataset_id
    required    string    path    dataset_id
```

## 请求示例

```bash
hcloud DataArtsInsight ListPermissionConfig --cli-profile=profileName --project_id=value --X-Workspace-Id=value --dataset_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  row_permission_config.is_open
    boolean    是否开启行权限
  row_permission_config.is_open_by_condition
    boolean    是否开启条件组合授权
  row_permission_config.others_has_permission_by_condition
    boolean    其他用户（未在行级条件组合授权中指定）的权限
  row_permission_config.is_open_by_tag
    boolean    行列权限额外配置, 如是否开启行级条件组合授权
  col_permission_config.is_open
    boolean    是否开启列权限
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "col_permission_config": {
    "is_open": true
  },
  "row_permission_config": {
    "is_open": true,
    "is_open_by_condition": true,
    "is_open_by_tag": true,
    "others_has_permission_by_condition": false
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
