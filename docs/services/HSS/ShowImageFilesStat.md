# ShowImageFilesStat

查询镜像文件统计信息，若镜像为cicd镜像，只需传参image_id,无需关注组织名称，镜像名称和镜像版本名称；若镜像类型为其他镜像类型，组织名称，镜像名称和镜像版本名称必填。

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/image/{{image_id}}/files-statistics`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --region
    required    string    header    Region ID
  --image_id
    required    string    path    镜像id
  --image_type
    required    string    query    镜像类型，包含如下:
      - private_image : 私有镜像仓库
      - shared_image : 共享镜像仓库
      - local_image : 本地镜像
      - instance_image : 企业镜像
      - registry : 仓库镜像
      - local : 本地镜像，用于查询全局数据
  --enterprise_project_id
    optional    string    query    主机所属的企业项目ID。
    开通企业项目功能后才需要配置企业项目。
    企业项目ID默认取值为“0”，表示默认企业项目。如果需要查询所有企业项目下的主机，请传参“all_granted_eps”。如果您只有某个企业项目的权限，则需要传递该企业项目ID，查询该企业项目下的主机，否则会因权限不足而报错。
  --image_name
    optional    string    query    镜像名称
  --namespace
    optional    string    query    组织名称
  --tag_name
    optional    string    query    镜像版本名称
```

## 请求示例

1. 执行 `hcloud HSS ShowImageFilesStat --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud HSS ShowImageFilesStat --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "image_id": "value",
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": "value",
    "image_name": "value",
    "image_type": "value",
    "namespace": "value",
    "tag_name": "value"
  }
}
```

```bash
hcloud HSS ShowImageFilesStat --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total_files_num
    integer    镜像文件总数
  total_files_size
    integer    镜像文件大小
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "total_files_num": 11,
  "total_files_size": 11
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
