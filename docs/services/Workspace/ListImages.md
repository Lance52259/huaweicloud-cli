# ListImages

该接口用于查询云桌面支持的产品镜像列表。

- 云服务：Workspace（Workspace）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/images`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --architecture
    optional    string    query    镜像架构：x86。
  --image_id
    optional    string    query    镜像Id。
  --image_type
    optional    string    query    镜像类型。
    -gold  公共镜像
    -private  私有镜像
  --limit
    optional    integer    query    每页数量，范围0-100，默认100。
  --offset
    optional    integer    query    偏移量,默认0。
  --os_type
    optional    string    query    产品镜像的操作系统类型，如Windows。
  --package_type
    optional    string    query    套餐系列。
  --platform
    optional    string    query    镜像系统类型,如Windows。
  --sort_field
    optional    string    query    用于排序，表示按照哪个字段排序。取值为镜像属性name、created_at字段，默认为name。
  --sort_type
    optional    string    query    用于排序，表示升序还是降序，取值为asc和desc。与sort_field一起组合使用，默认为升序asc。
```

## 请求示例

1. 执行 `hcloud Workspace ListImages --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Workspace ListImages --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "architecture": "value",
    "image_id": "value",
    "image_type": "value",
    "limit": 1,
    "offset": 1,
    "os_type": "value",
    "package_type": "value",
    "platform": "value",
    "sort_field": "value",
    "sort_type": "value"
  }
}
```

```bash
hcloud Workspace ListImages --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  images.[N].id
    string    镜像ID。
  images.[N].image_type
    string    镜像类型，目前支持以下类型： 公共镜像：gold 私有镜像：private。
  images.[N].os_type
    string    操作系统类型，目前取值Linux， Windows，Other。
  images.[N].architecture
    string    操作系统架构，目前取值arm，x86。
  images.[N].os_version
    string    操作系统具体版本。
  images.[N].disk_format
    string    镜像格式，目前支持vhd，raw，qcow2，zvhd2格式。
  images.[N].name
    string    镜像名称。
  images.[N].min_ram
    integer    镜像运行需要的最小内存，单位为MB。参数取值依据弹性云服务器的规格限制，一般设置为0。
  images.[N].min_disk
    integer    镜像运行需要的最小磁盘，单位为GB 。取值为40～1024GB。
  images.[N].product_code
    string    镜像的产品编码。
  images.[N].created_at
    string    创建时间。格式为UTC时间。
  images.[N].kms_id
    string    镜像kmsId。
  total_count
    integer    对象总数。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "images": [
    {
      "disk_format": "qcow2",
      "id": "d6b368bc-a24d-4fb5-a8fb-727356a53f33",
      "image_type": "gold",
      "min_disk": 50,
      "min_ram": 0,
      "name": "Euler_Online_Tenant_vAG",
      "os_type": "Linux",
      "os_version": "EulerOS 2.2 64bit"
    },
    {
      "disk_format": "qcow2",
      "id": "bef99a44-2b6a-4ef9-b1a2-204a4910e374",
      "image_type": "gold",
      "min_disk": 60,
      "min_ram": 0,
      "name": "FA-LZ-x86vAG-801temp",
      "os_type": "Linux",
      "os_version": "EulerOS 2.5 64bit"
    }
  ],
  "total_count": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
