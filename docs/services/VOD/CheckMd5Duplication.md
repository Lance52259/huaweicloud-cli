# CheckMd5Duplication

校验媒资文件是否已存储于视频点播服务中。

- 云服务：VOD（VOD）
- 接口版本：v1
- 请求方式：`GET /v1.0/{{project_id}}/asset/duplication`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Sdk-Date
    optional    string    header    使用AK/SK方式认证时必选，请求的发生时间。
  --md5
    required    string    query    文件MD5。
    
    建议参考[上传校验](https://support.huaweicloud.com/api-vod/vod_04_0212.html#vod_04_0212__section575102165412)生成对应的MD5值。
  --size
    required    integer    query    文件大小
```

## 请求示例

```bash
hcloud VOD CheckMd5Duplication --cli-profile=profileName --project_id=value --md5=value --size=1
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  is_duplicated
    integer    是否重复。
    
    取值如下：
    - 0：表示不重复。
    - 1：表示重复。
  asset_ids.[N]
    array<string>    重复的媒资ID
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "asset_ids": [
    "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"
  ],
  "is_duplicated": 1
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "VOD.10053",
  "error_msg": "The request parameter is illegal, illegal field: {xx}."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
