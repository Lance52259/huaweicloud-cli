# AttachServerVolume

把磁盘挂载到弹性云服务器上。

- 云服务：ECS（ECS）
- 接口版本：v2
- 请求方式：`POST /v1/{{project_id}}/cloudservers/{{server_id}}/attachvolume`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --server_id
    required    string    path    云服务器ID。
  --volumeAttachment.volumeId
    required    string    body    待挂载磁盘的磁盘ID，UUID格式。
  --dry_run
    optional    boolean    body    是否只预检此次请求。
    
    - true：发送检查请求，不会挂载磁盘。检查项包括是否填写了必需参数、请求格式、业务限制。如果检查不通过，则返回对应错误。如果检查通过，则返回响应结果。
    - false：发送正常请求，通过检查后并且进行挂载磁盘请求。
    默认值：false
  --volumeAttachment.count
    optional    integer    body    云硬盘的个数。
    
    该字段于dry_run为true并且volumeId不存在时有效，如果该字段不存在，默认为1。
  --volumeAttachment.device
    optional    string    body    磁盘挂载点。
    
    > 说明：
    
    - 新增加的磁盘挂载点不能和已有的磁盘挂载点相同。
    
    - 对于采用XEN虚拟化类型的弹性云服务器，device为必选参数；系统盘挂载点请指定/dev/sda；数据盘挂载点请按英文字母顺序依次指定，如/dev/sdb，/dev/sdc，如果指定了以“/dev/vd”开头的挂载点，系统默认改为“/dev/sd”。
    
    - 对于采用KVM虚拟化类型的弹性云服务器，系统盘挂载点请指定/dev/vda；数据盘挂载点可不用指定，也可按英文字母顺序依次指定，如/dev/vdb，/dev/vdc，如果指定了以“/dev/sd”开头的挂载点，系统默认改为“/dev/vd”。
  --volumeAttachment.hw:passthrough
    optional    string    body    - true: 表示云硬盘的设备类型为SCSI类型，即允许ECS操作系统直接访问底层存储介质。支持SCSI锁命令
    - false: 表示云硬盘的设备类型为VBD (虚拟块存储设备 , Virtual Block Device)类型，VBD只能支持简单的SCSI读写命令。
    该字段于dry_run为true并且volumeId不存在时有效且为必选字段。
  --volumeAttachment.volume_type
    optional    string    body    云硬盘类型。
    
    该字段于dry_run为true并且volumeId不存在时有效且为必选字段。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud ECS AttachServerVolume --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ECS AttachServerVolume --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "dry_run": false,
    "volumeAttachment": {
      "count": 0,
      "device": "/dev/sda",
      "hw:passthrough": "string",
      "volumeId": "a26887c6-c47b-4654-abb5-dfadf7d3f803",
      "volume_type": "string"
    }
  },
  "path": {
    "project_id": "value",
    "server_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud ECS AttachServerVolume --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  job_id
    string    提交任务成功后返回的任务ID，用户可以使用该ID对任务执行情况进行查询。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "job_id": "70a599e0-31e7-49b7-b260-868f441e862b"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
