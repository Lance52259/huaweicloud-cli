# ListImageBasicImage

查询镜像的基础镜像信息，若镜像类型为cicd镜像，则需传参镜像类型和镜像id唯一确定一条cicd镜像信息；若镜像类型为其他镜像仓类型，需要传参镜像类型、组织名称、镜像名称、镜像版本名称唯一确定一条其他镜像信息。

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/image/{{image_id}}/basic-image`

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
      - instance_image : 企业镜像
      - cicd : cicd镜像
      - harbor ：Harbor仓库镜像
  --enterprise_project_id
    optional    string    query    主机所属的企业项目ID。
    开通企业项目功能后才需要配置企业项目。
    企业项目ID默认取值为“0”，表示默认企业项目。如果需要查询所有企业项目下的主机，请传参“all_granted_eps”。如果您只有某个企业项目的权限，则需要传递该企业项目ID，查询该企业项目下的主机，否则会因权限不足而报错。
  --image_name
    optional    string    query    镜像名称
  --image_version
    optional    string    query    镜像版本名称
  --limit
    optional    integer    query    每页显示个数
  --namespace
    optional    string    query    组织名称
  --offset
    optional    integer    query    偏移量：指定返回记录的开始位置
  --os_name
    optional    string    query    os名称
```

## 请求示例

1. 执行 `hcloud HSS ListImageBasicImage --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud HSS ListImageBasicImage --skeleton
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
    "image_version": "value",
    "limit": 1,
    "namespace": "value",
    "offset": 1,
    "os_name": "value"
  }
}
```

```bash
hcloud HSS ListImageBasicImage --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total_num
    integer    总数
  data_list.[N].os_name
    string    基础镜像的系统名称
  data_list.[N].os_version
    string    基础镜像的系统版本
  data_list.[N].layer_digest
    string    基础镜像的层digest
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data_list": [
    {
      "layer_digest": "sha256:27833a3ba0a545deda33bb01eaf95a14d05d43bf30bce9267d92d17f069fe897",
      "os_name": "Debian",
      "os_version": "9"
    }
  ],
  "total_num": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
