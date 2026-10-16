# ListTenantVersionConfig

查询版本列表，支持按版本类型、版本号、操作系统类型、发布时间段、版本状态、版本说明条件查询。版本说明模糊查询会同时搜索SRE配置的版本说明和租户自定义的版本说明。

- 云服务：Workspace（Workspace）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/version-config`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --version_type
    required    integer    query    版本类型：0-服务端 1-客户端（必传）
  --limit
    optional    integer    query    每页数量，默认10，最大20000
  --offset
    optional    integer    query    偏移量，默认0
  --os_type
    optional    integer    query    操作系统类型：0-windows 1-android 2-mac 3-linux_UOS 4-linux_ubuntu 5-linux_Kylin 6-linux
  --publish_time_begin
    optional    string    query    发布时间开始（格式：yyyy-MM-dd HH:mm:ss）
  --publish_time_end
    optional    string    query    发布时间结束（格式：yyyy-MM-dd HH:mm:ss）
  --release_note
    optional    string    query    版本说明（支持模糊查询，会同时搜索SRE配置的版本说明和租户自定义的版本说明）
  --version
    optional    string    query    版本号（支持模糊查询）
  --version_status
    optional    string    query    版本状态：PREVIEW-预览 RELEASED-已发布 OFFLINE-已下线 OBSOLETE-已废弃
```

## 请求示例

1. 执行 `hcloud Workspace ListTenantVersionConfig --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Workspace ListTenantVersionConfig --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1,
    "os_type": 1,
    "publish_time_begin": "value",
    "publish_time_end": "value",
    "release_note": "value",
    "version": "value",
    "version_status": "value",
    "version_type": 1
  }
}
```

```bash
hcloud Workspace ListTenantVersionConfig --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total_count
    integer    总记录数
  records.[N].id
    string    版本ID
  records.[N].version
    string    版本号
  records.[N].version_type
    integer    版本类型：0-服务端 1-客户端
  records.[N].os_type
    integer    操作系统类型：0-windows 1-android 2-mac 3-linux_UOS 4-linux_ubuntu 5-linux_Kylin 6-linux 7-linux_ubuntu_soft 8-linux_kylin_v10
  records.[N].release_note
    string    更新说明
  records.[N].custom_release_note
    string    租户自定义更新说明
  records.[N].version_download_url
    string    版本下载地址
  records.[N].description
    string    描述
  records.[N].version_status
    string    版本状态：PREVIEW-预览 RELEASED-已发布 OFFLINE-已下线 OBSOLETE-已废弃
  records.[N].publish_time
    string    发布时间
  records.[N].stop_time
    string    停止服务时间
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "records": [
    {
      "custom_release_note": "{\n  \"zh-CN\": {\n    \"added\": [\"新增登录方式\"],\n    \"optimized\": [\"优化页面加载速度\"]\n  }\n}",
      "description": "测试版本",
      "id": "123456",
      "os_type": 0,
      "publish_time": "2024-01-01T00:00:00",
      "release_note": "{\n  \"zh-CN\": {\n    \"added\": [\"新增登录方式\"],\n    \"optimized\": [\"优化页面加载速度\"]\n  }\n}",
      "stop_time": "2028-01-01T00:00:00",
      "version": "24.6.3",
      "version_download_url": "https://download-package.com",
      "version_status": "RELEASED",
      "version_type": 0
    }
  ],
  "total_count": 100
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
