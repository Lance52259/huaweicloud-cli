# UpgradeCore

该接口用于将低版本的ES升级到高版本或同版本ES。

- 云服务：CSS（CSS）
- 接口版本：v1
- 请求方式：`POST /v1.0/{{project_id}}/clusters/{{cluster_id}}/inst-type/{{inst_type}}/image/upgrade`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --cluster_id
    required    string    path    指定待升级的集群ID。
  --inst_type
    required    string    path    指定待升级的节点类型，当前仅支持all。
  --agency
    required    string    body    委托名称，委托给CSS，允许CSS调用您的其他云服务。
  --indices_backup_check
    required    boolean    body    是否进行备份校验。
    - true：进行校验。
    - false：不进行校验。
  --target_image_id
    required    string    body    目标镜像版本ID。
  --upgrade_type
    required    string    body    升级类型。
    - same：同版本。
    - cross：跨版本。
  --batch_size
    optional    integer    body    数据节点迁移数据并发度。
  --cluster_load_check
    optional    boolean    body    是否校验负载。默认为true。
    - true：进行校验。
    - false：不进行校验。
```

## 请求示例

1. 执行 `hcloud CSS UpgradeCore/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CSS UpgradeCore/v1 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "agency": "value",
    "batch_size": 1,
    "cluster_load_check": true,
    "indices_backup_check": true,
    "target_image_id": "value",
    "upgrade_type": "value"
  },
  "path": {
    "cluster_id": "value",
    "inst_type": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud CSS UpgradeCore/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
