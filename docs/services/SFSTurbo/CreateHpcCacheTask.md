# CreateHpcCacheTask

创建数据导入导出任务

- 云服务：SFSTurbo（SFSTurbo）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/sfs-turbo/{{share_id}}/hpc-cache/task`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --share_id
    required    string    path    文件系统ID
  --dest_target
    required    string    body    目前只支持和src_target保持一致
  --src_target
    required    string    body    联动目录名称
  --type
    required    string    body    任务类型，当前支持import(附加元数据导入)，import_metadata(快速导入)，preload(数据预热)，export(导出)。
    
    附加元数据导入方式会导入OBS对象的元数据（名称、大小、最后修改时间）以及来源于SFS Turbo 导出时的附加元数据（如uid、gid、mode）。
    
    快速导入方式仅会导入OBS对象的元数据（名称、大小、最后修改时间），不会导入其它附加元数据（如uid、gid、mode），SFS Turbo会生成默认的附加元数据。
    
    数据预热功能会同时导入元数据和数据内容，数据预热中的元数据导入采用快速导入方式，不会导入其它附加元数据（如uid、gid、mode）。
    
    数据导出功能会将您在联动目录里创建的文件，以及对从OBS导入后又做过修改的文件导出存储到OBS桶里。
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
  --dest_prefix
    optional    string    body    目前只支持和src_prefix保持一致
  --src_prefix
    optional    string    body    导入导出任务的源端路径前缀，导入时不需要包含OBS桶名，导出时不需要包含联动目录名称。
    
    当 type 为 import、import_metadata、preload 时，该参数必须是 OBS后端存储内的相对路径前缀。
    当 type 为 export 时，该参数必须是文件系统内file_system_path下的相对路径前缀。
    
    如果不带该字段，导入时会导入绑定OBS桶内的所有对象，导出时会导出联动目录下的所有文件。限制如下：
    - 长度为1~1024个字符之间
    - 不能包含以下字符：\:*?"<>|
    - 不能以英文句号.开头和结尾
```

## 请求示例

1. 执行 `hcloud SFSTurbo CreateHpcCacheTask --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SFSTurbo CreateHpcCacheTask --skeleton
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
    },
    "dest_prefix": "value",
    "dest_target": "value",
    "src_prefix": "value",
    "src_target": "value",
    "type": "value"
  },
  "path": {
    "project_id": "value",
    "share_id": "value"
  }
}
```

```bash
hcloud SFSTurbo CreateHpcCacheTask --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 202）字段：

```text
  task_id
    string    任务ID
```

## 输出示例

### 成功响应示例（HTTP 202）

```json
{
  "task_id": "7bd2a9b6-xxxx-4605-xxxx-512d636001b0"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "errCode": "SFS.TURBO.0001",
  "errMsg": "parameter error"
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
