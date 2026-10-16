# ListImages

查询自定义镜像列表

- 云服务：CPH（CPH）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/cloud-phone/images`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --create_since
    optional    integer    query    起始时间
  --create_until
    optional    integer    query    截止时间
  --image_id
    optional    string    query    镜像id
  --image_name
    optional    string    query    镜像名称
  --image_type
    optional    string    query    镜像类型。
    - private：私有镜像
    - share：共享镜像
  --limit
    optional    integer    query    每页返回的资源个数。取值范围：1~100（默认值为100），一般设置为10、20、50。
  --offset
    optional    integer    query    偏移量为一个大于等于0整数，表示查询该偏移量后面的所有的资源数，默认值为0。
  --src_project_id
    optional    string    query    共享镜像账号的projectId
  --status
    optional    integer    query    镜像状态。
    - 0：CREATING 创建中
    - 1：PRODUCTION 生产态，可使用
    - 2：CREATE_FAILED 创建失败
```

## 请求示例

1. 执行 `hcloud CPH ListImages --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CPH ListImages --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "create_since": 1,
    "create_until": 1,
    "image_id": "value",
    "image_name": "value",
    "image_type": "value",
    "limit": 1,
    "offset": 1,
    "src_project_id": "value",
    "status": 1
  }
}
```

```bash
hcloud CPH ListImages --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  image_infos.[N].domain_id
    string    镜像所属租户
  image_infos.[N].image_name
    string    镜像名称
  image_infos.[N].update_time
    string    镜像更新时间
  image_infos.[N].create_time
    string    镜像创建时间
  image_infos.[N].image_size
    integer    镜像大小，单位byte
  image_infos.[N].project_id
    string    project_id（当image_type为private时，才会返回此字段)
  image_infos.[N].image_id
    string    镜像ID
  image_infos.[N].image_version
    string    镜像AOSP版本
  image_infos.[N].image_type
    string    镜像类型 私有镜像：private 共享镜像：share
  image_infos.[N].status
    integer    镜像状态。
    - 0：CREATING 创建中
    - 1：PRODUCTION 生产态，可使用
    - 2：CREATE_FAILED 创建失败
  image_infos.[N].src_project_id
    string    共享镜像账号的projectId（当image_type为share时，才会返回此字段)
  total
    integer    总条数
  request_id
    string    请求的唯一标识ID。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "image_infos": [
    {
      "create_time": "2024-04-11T06:38:21Z",
      "domain_id": "4a2a9967e4514c388a4c945efcbab9d6",
      "image_id": "23030320230421e300221a2000004433",
      "image_name": "cph-private-image",
      "image_size": 1306150912,
      "image_type": "private",
      "image_version": "AOSP 9.0",
      "project_id": "3a63a229aa6e47bab2153b44a7f3f50d",
      "status": 1,
      "update_time": "2024-04-11T06:38:21Z"
    }
  ],
  "request_id": "bff458ad55f24751b0b226119ab4f9fd",
  "total": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
