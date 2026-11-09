# ShowBucketRegion

查询桶对应的region

- 云服务：OMS（OMS）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/objectstorage/buckets/regions`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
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
  --ak
    optional    string    body    源端桶的AK（最大长度100个字符），task_type为非url_list时，本参数为必选。
  --app_id
    optional    string    body    腾讯云APPID，当源端为腾讯云时，需要填写此参数，您可以在腾讯云控制台账号信息页面获取。
  --connection_string
    optional    string    body    连接字符串，用于微软云Blob鉴权
  --json_auth_file
    optional    string    body    用于谷歌云Cloud Storage鉴权
  --sk
    optional    string    body    源端桶的SK（最大长度100个字符），task_type为非url_list时，本参数为必选。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud OMS ShowBucketRegion --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud OMS ShowBucketRegion --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "ak": "xxxxak",
    "app_id": "apptest123",
    "bucket_name": "xxx",
    "cloud_type": "HuaweiCloud",
    "connection_string": "string",
    "json_auth_file": "string",
    "sk": "xxxxsk"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud OMS ShowBucketRegion --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    string    region ID
  name
    string    region 名称
  support
    boolean    此region是否支持迁移
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "id": "string",
  "name": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
