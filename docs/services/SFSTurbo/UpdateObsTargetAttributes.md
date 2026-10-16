# UpdateObsTargetAttributes

更新后端存储属性

- 云服务：SFSTurbo（SFSTurbo）
- 接口版本：v1
- 请求方式：`PUT /v1/{{project_id}}/sfs-turbo/shares/{{share_id}}/targets/{{target_id}}/attributes`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --share_id
    required    string    path    文件系统ID
  --target_id
    required    string    path    绑定关系ID
  --attributes.dir_mode
    optional    integer    body    导入的目录权限。取值范围是0到777。
    
    第一位表示目录所有者的权限，取值范围是0到7；第二位表示目录所属用户组的权限，取值范围是0到7；第三位表示其他用户的权限，取值范围是0到7。目录所有者由uid指定，目录所属用户组由gid指定，不是目录所有者且不在目录所属用户组的用户为其他用户。
    
    数字4、2、1分别表示读、写、执行权限，这些数字相加，即可得到所需的权限组合。例如：750中第一位7代表该目录所有者对该目录具有读、写、执行权限；第二位5代表该目录所属用户组对该目录具有读、执行权限；第三位0代表其他用户对该文件无权限。
  --attributes.file_mode
    optional    integer    body    导入的文件权限。取值范围是0到777。
    
    第一位表示文件所有者的权限，取值范围是0到7；第二位表示文件所属用户组的权限，取值范围是0到7；第三位表示其他用户的权限，取值范围是0到7。文件所有者由uid指定，文件所属用户组由gid指定，不是文件所有者且不在文件所属用户组的用户为其他用户。
    
    数字4、2、1分别表示读、写、执行权限，这些数字相加，即可得到所需的权限组合。例如：750中第一位7代表该文件所有者对该文件具有读、写、执行权限；第二位5代表该文件所属用户组对该文件具有读、执行权限；第三位0代表其他用户对该文件无权限。
  --attributes.gid
    optional    integer    body    导入对象所属用户组id，默认值是0，取值范围是0到4,294,967,294（即2^32-2）。
  --attributes.uid
    optional    integer    body    导入对象所有者的用户id，默认值是0，取值范围是0到4,294,967,294（即2^32-2）。
```

## 请求示例

1. 执行 `hcloud SFSTurbo UpdateObsTargetAttributes --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SFSTurbo UpdateObsTargetAttributes --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "attributes": {
      "dir_mode": 1,
      "file_mode": 1,
      "gid": 1,
      "uid": 1
    }
  },
  "path": {
    "project_id": "value",
    "share_id": "value",
    "target_id": "value"
  }
}
```

```bash
hcloud SFSTurbo UpdateObsTargetAttributes --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  target_id
    string    绑定关系Id
  attributes.file_mode
    integer    导入的文件权限。取值范围是0到777。
    
    第一位表示文件所有者的权限，取值范围是0到7；第二位表示文件所属用户组的权限，取值范围是0到7；第三位表示其他用户的权限，取值范围是0到7。文件所有者由uid指定，文件所属用户组由gid指定，不是文件所有者且不在文件所属用户组的用户为其他用户。
    
    数字4、2、1分别表示读、写、执行权限，这些数字相加，即可得到所需的权限组合。例如：750中第一位7代表该文件所有者对该文件具有读、写、执行权限；第二位5代表该文件所属用户组对该文件具有读、执行权限；第三位0代表其他用户对该文件无权限。
  attributes.dir_mode
    integer    导入的目录权限。取值范围是0到777。
    
    第一位表示目录所有者的权限，取值范围是0到7；第二位表示目录所属用户组的权限，取值范围是0到7；第三位表示其他用户的权限，取值范围是0到7。目录所有者由uid指定，目录所属用户组由gid指定，不是目录所有者且不在目录所属用户组的用户为其他用户。
    
    数字4、2、1分别表示读、写、执行权限，这些数字相加，即可得到所需的权限组合。例如：750中第一位7代表该目录所有者对该目录具有读、写、执行权限；第二位5代表该目录所属用户组对该目录具有读、执行权限；第三位0代表其他用户对该文件无权限。
  attributes.uid
    integer    导入对象所有者的用户id，默认值是0，取值范围是0到4,294,967,294（即2^32-2）。
  attributes.gid
    integer    导入对象所属用户组id，默认值是0，取值范围是0到4,294,967,294（即2^32-2）。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "attributes": {
    "dir_mode": 640,
    "file_mode": 750,
    "gid": 0,
    "uid": 0
  },
  "target_id": "00000334-xxxx-402d-a5d4-bxxxxx87b939"
}
```
### 错误响应示例（HTTP 404）

```json
{
  "errCode": "SFS.TURBO.0126",
  "errMsg": "target not found, not bound yet"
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
