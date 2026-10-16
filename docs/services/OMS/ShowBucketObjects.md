# ShowBucketObjects

查询桶对象列表

- 云服务：OMS（OMS）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/objectstorage/buckets/objects`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --behind_filename
    required    string    body    分页信息，当前页最后一个对象名称（偏移量）
  --bucket_name
    required    string    body    桶名
  --cloud_type
    required    string    body    云类型
    AWS：亚马逊
    Aliyun：阿里云
    Qiniu：七牛云
    QingCloud：青云
    Tencent：腾讯云
    Baidu：百度云
    KingsoftCloud：金山云
    Azure：微软云
    UCloud：优刻得
    HuaweiCloud：华为云
    Google: 谷歌云
    URLSource：URL
    HEC：HEC
  --data_center
    required    string    body    数据中心，区域
  --file_path
    required    string    body    目标桶中需要查询的对象文件路径，/结尾
  --page_size
    required    integer    body    分页信息，页大小
  --ak
    optional    string    body    源端桶的AK（最大长度100个字符）
  --app_id
    optional    string    body    腾讯云APPID，当源端为腾讯云时，需要填写此参数，您可以在腾讯云控制台账号信息页面获取。
  --connection_string
    optional    string    body    连接字符串，用于微软云Blob鉴权
  --json_auth_file
    optional    string    body    用于谷歌云Cloud Storage鉴权
  --sk
    optional    string    body    源端桶的SK（最大长度100个字符）
```

## 请求示例

1. 执行 `hcloud OMS ShowBucketObjects --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud OMS ShowBucketObjects --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "ak": "value",
    "app_id": "value",
    "behind_filename": "value",
    "bucket_name": "value",
    "cloud_type": "value",
    "connection_string": "value",
    "data_center": "value",
    "file_path": "value",
    "json_auth_file": "value",
    "page_size": 1,
    "sk": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud OMS ShowBucketObjects --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  next_page
    boolean    是否存在下一页
  next_marker
    string    查询下一页所需要的标记（此页末尾对象名，偏移量）
  records.[N].name
    string    对象名
  records.[N].size
    string    对象大小，若对象无size属性，则返回--
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "next_marker": null,
  "next_page": false,
  "records": [
    {
      "name": "xxxx",
      "size": "--"
    },
    {
      "name": "xxxx",
      "size": "73.59 MB"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
