# UpgradeCore

该接口用于将低版本的ES升级到高版本或同版本ES。

- 云服务：CSS（CSS）
- 接口版本：v1
- 请求方式：`POST /v1.0/{{project_id}}/clusters/{{cluster_id}}/inst-type/{{inst_type}}/image/upgrade`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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

1. **获取操作参数JSON骨架**

执行 `hcloud CSS UpgradeCore/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CSS UpgradeCore/v1 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "agency": "css-test-agency",
    "batch_size": 0,
    "cluster_load_check": true,
    "indices_backup_check": true,
    "target_image_id": "{target_image_id}",
    "upgrade_type": "same"
  },
  "path": {
    "cluster_id": "value",
    "inst_type": "value",
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud CSS UpgradeCore/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例


## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
