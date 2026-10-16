# ListBackendTargets

查询后端存储列表

- 云服务：SFSTurbo（SFSTurbo）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/sfs-turbo/shares/{{share_id}}/targets`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --share_id
    required    string    path    文件系统ID
  --limit
    optional    integer    query    查询列表返回元素个数
  --marker
    optional    string    query    查询列表偏移量
```

## 请求示例

```bash
hcloud SFSTurbo ListBackendTargets --cli-profile=profileName --project_id=value --share_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  count
    integer    后端存储列表个数
  targets.[N].target_id
    string    绑定关系ID
  targets.[N].creation_time
    string    绑定关系创建时间
  targets.[N].file_system_path
    string    联动目录名称
  targets.[N].failure_details.message
    string    错误信息
  targets.[N].lifecycle
    string    绑定状态
  targets.[N].obs.bucket
    string    OBS桶名称
  targets.[N].obs.endpoint
    string    OBS桶所在的区域域名
  targets.[N].obs.policy.auto_export_policy.events.[N]
    array<string>    后端存储自动导出到OBS桶的数据更新类型。
  targets.[N].obs.policy.auto_export_policy.prefix
    string    后端存储内对象匹配前缀
  targets.[N].obs.policy.auto_export_policy.suffix
    string    后端存储内对象匹配后缀
  targets.[N].obs.attributes.file_mode
    integer    导入的文件权限。取值范围是0到777。
    
    第一位表示文件所有者的权限，取值范围是0到7；第二位表示文件所属用户组的权限，取值范围是0到7；第三位表示其他用户的权限，取值范围是0到7。文件所有者由uid指定，文件所属用户组由gid指定，不是文件所有者且不在文件所属用户组的用户为其他用户。
    
    数字4、2、1分别表示读、写、执行权限，这些数字相加，即可得到所需的权限组合。例如：750中第一位7代表该文件所有者对该文件具有读、写、执行权限；第二位5代表该文件所属用户组对该文件具有读、执行权限；第三位0代表其他用户对该文件无权限。
  targets.[N].obs.attributes.dir_mode
    integer    导入的目录权限。取值范围是0到777。
    
    第一位表示目录所有者的权限，取值范围是0到7；第二位表示目录所属用户组的权限，取值范围是0到7；第三位表示其他用户的权限，取值范围是0到7。目录所有者由uid指定，目录所属用户组由gid指定，不是目录所有者且不在目录所属用户组的用户为其他用户。
    
    数字4、2、1分别表示读、写、执行权限，这些数字相加，即可得到所需的权限组合。例如：750中第一位7代表该目录所有者对该目录具有读、写、执行权限；第二位5代表该目录所属用户组对该目录具有读、执行权限；第三位0代表其他用户对该文件无权限。
  targets.[N].obs.attributes.uid
    integer    导入对象所有者的用户id，默认值是0，取值范围是0到4,294,967,294（即2^32-2）。
  targets.[N].obs.attributes.gid
    integer    导入对象所属用户组id，默认值是0，取值范围是0到4,294,967,294（即2^32-2）。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 1,
  "targets": [
    {
      "creation_time": "2023-10-10T12:02:03",
      "file_system_path": "sfsturboDirName",
      "obs": {
        "bucket": "myBucket",
        "endpoint": "obs.region.example.com"
      },
      "target_id": "00000334-xxxx-402d-a5d4-bxxxxx87b939"
    }
  ]
}
```
### 错误响应示例（HTTP 404）

```json
{
  "errCode": "SFS.TURBO.0002",
  "errMsg": "share not exist"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "errCode": "SFS.TURBO.0005",
  "errMsg": "Internal server error"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
