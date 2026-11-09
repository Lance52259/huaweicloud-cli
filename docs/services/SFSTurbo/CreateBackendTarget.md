# CreateBackendTarget

为SFS Turbo 文件系统绑定后端存储

- 云服务：SFSTurbo（SFSTurbo）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/sfs-turbo/shares/{{share_id}}/targets`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --share_id
    required    string    path    文件系统id
  --file_system_path
    required    string    body    联动目录名称，SFS Turbo会在文件系统根目录下以该名称创建一个子目录，该目录用于绑定后端存储。必须是文件系统根目录下不存在的目录名。限制如下：
    - 长度不能超过63个字符，子目录名称不能是“.”或“..”
    - 不支持多层目录，不能包含字符'/'
  --obs.bucket
    required    string    body    OBS桶名称
  --obs.endpoint
    required    string    body    OBS桶所在的区域域名
  --obs.attributes.dir_mode
    optional    integer    body    导入的目录权限。取值范围是0到777。
    
    第一位表示目录所有者的权限，取值范围是0到7；第二位表示目录所属用户组的权限，取值范围是0到7；第三位表示其他用户的权限，取值范围是0到7。目录所有者由uid指定，目录所属用户组由gid指定，不是目录所有者且不在目录所属用户组的用户为其他用户。
    
    数字4、2、1分别表示读、写、执行权限，这些数字相加，即可得到所需的权限组合。例如：750中第一位7代表该目录所有者对该目录具有读、写、执行权限；第二位5代表该目录所属用户组对该目录具有读、执行权限；第三位0代表其他用户对该文件无权限。
  --obs.attributes.file_mode
    optional    integer    body    导入的文件权限。取值范围是0到777。
    
    第一位表示文件所有者的权限，取值范围是0到7；第二位表示文件所属用户组的权限，取值范围是0到7；第三位表示其他用户的权限，取值范围是0到7。文件所有者由uid指定，文件所属用户组由gid指定，不是文件所有者且不在文件所属用户组的用户为其他用户。
    
    数字4、2、1分别表示读、写、执行权限，这些数字相加，即可得到所需的权限组合。例如：750中第一位7代表该文件所有者对该文件具有读、写、执行权限；第二位5代表该文件所属用户组对该文件具有读、执行权限；第三位0代表其他用户对该文件无权限。
  --obs.attributes.gid
    optional    integer    body    导入对象所属用户组id，默认值是0，取值范围是0到4,294,967,294（即2^32-2）。
  --obs.attributes.uid
    optional    integer    body    导入对象所有者的用户id，默认值是0，取值范围是0到4,294,967,294（即2^32-2）。
  --obs.policy.auto_export_policy.events.[N]
    optional    array<string>    body    后端存储自动导出到OBS桶的数据更新类型。
  --obs.policy.auto_export_policy.prefix
    optional    string    body    后端存储内对象匹配前缀
  --obs.policy.auto_export_policy.suffix
    optional    string    body    后端存储内对象匹配后缀
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud SFSTurbo CreateBackendTarget --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SFSTurbo CreateBackendTarget --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "file_system_path": "string",
    "obs": {
      "attributes": {
        "dir_mode": 0,
        "file_mode": 0,
        "gid": 0,
        "uid": 0
      },
      "bucket": "string",
      "endpoint": "string",
      "policy": {
        "auto_export_policy": {
          "events": [
            {}
          ],
          "prefix": "string",
          "suffix": "string"
        }
      }
    }
  },
  "path": {
    "project_id": "value",
    "share_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud SFSTurbo CreateBackendTarget --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 202）字段：

```text
  target_id
    string    绑定关系ID
  creation_time
    string    绑定关系创建时间
  failure_details.message
    string    错误信息
  file_system_path
    string    联动目录名称
  lifecycle
    string    绑定状态。
    
    如果返回状态为CREATING，您需要通过获取后端存储详细信息接口去轮询绑定完成状态。
    
    如果返回状态为AVAILABLE，代表绑定后端存储成功。
    
    如果返回状态MISCONFIGURED，代表绑定后端存储失败。DELETING 状态暂不支持。
  obs.bucket
    string    OBS桶名称
  obs.endpoint
    string    OBS桶所在的区域域名
  obs.policy.auto_export_policy.events.[N]
    array<string>    后端存储自动导出到OBS桶的数据更新类型。
  obs.policy.auto_export_policy.prefix
    string    后端存储内对象匹配前缀
  obs.policy.auto_export_policy.suffix
    string    后端存储内对象匹配后缀
  obs.attributes.file_mode
    integer    导入的文件权限。取值范围是0到777。
    
    第一位表示文件所有者的权限，取值范围是0到7；第二位表示文件所属用户组的权限，取值范围是0到7；第三位表示其他用户的权限，取值范围是0到7。文件所有者由uid指定，文件所属用户组由gid指定，不是文件所有者且不在文件所属用户组的用户为其他用户。
    
    数字4、2、1分别表示读、写、执行权限，这些数字相加，即可得到所需的权限组合。例如：750中第一位7代表该文件所有者对该文件具有读、写、执行权限；第二位5代表该文件所属用户组对该文件具有读、执行权限；第三位0代表其他用户对该文件无权限。
  obs.attributes.dir_mode
    integer    导入的目录权限。取值范围是0到777。
    
    第一位表示目录所有者的权限，取值范围是0到7；第二位表示目录所属用户组的权限，取值范围是0到7；第三位表示其他用户的权限，取值范围是0到7。目录所有者由uid指定，目录所属用户组由gid指定，不是目录所有者且不在目录所属用户组的用户为其他用户。
    
    数字4、2、1分别表示读、写、执行权限，这些数字相加，即可得到所需的权限组合。例如：750中第一位7代表该目录所有者对该目录具有读、写、执行权限；第二位5代表该目录所属用户组对该目录具有读、执行权限；第三位0代表其他用户对该文件无权限。
  obs.attributes.uid
    integer    导入对象所有者的用户id，默认值是0，取值范围是0到4,294,967,294（即2^32-2）。
  obs.attributes.gid
    integer    导入对象所属用户组id，默认值是0，取值范围是0到4,294,967,294（即2^32-2）。
```

## 输出示例

### 成功响应示例（HTTP 202）

```json
{
  "creation_time": "2023-11-19T04:02:03",
  "file_system_path": "sfsturboDirName",
  "lifecycle": "CREATING",
  "obs": {
    "bucket": "myBucket",
    "endpoint": "obs.region.example.com"
  },
  "target_id": "00000334-xxxx-402d-a5d4-bxxxxx87b939"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "errCode": "SFS.TURBO.0001",
  "errMsg": "request path/body parameters invalid"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "errCode": "SFS.TURBO.0005",
  "errMsg": "internal server error"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
