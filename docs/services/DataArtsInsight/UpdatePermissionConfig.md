# UpdatePermissionConfig

打开/关闭权限

- 云服务：DataArtsInsight（DataArtsInsight）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/datasets/{{dataset_id}}/permissions/config`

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
  --col_permission_config.is_open
    optional    boolean    body    是否开启列权限
  --row_permission_config.is_open
    optional    boolean    body    是否开启行权限
  --row_permission_config.is_open_by_condition
    optional    boolean    body    是否开启条件组合授权
  --row_permission_config.is_open_by_tag
    optional    boolean    body    行列权限额外配置, 如是否开启行级条件组合授权
  --row_permission_config.others_has_permission_by_condition
    optional    boolean    body    其他用户（未在行级条件组合授权中指定）的权限
```

## 请求示例

1. 执行 `hcloud DataArtsInsight UpdatePermissionConfig --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DataArtsInsight UpdatePermissionConfig --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "col_permission_config": {
      "is_open": true
    },
    "row_permission_config": {
      "is_open": true,
      "is_open_by_condition": true,
      "is_open_by_tag": true,
      "others_has_permission_by_condition": true
    }
  },
  "path": {
    "dataset_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud DataArtsInsight UpdatePermissionConfig --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  data
    boolean    是否成功。 true, false
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data": true
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
