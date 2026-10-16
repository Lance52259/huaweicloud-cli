# ListInstancesV2

查询专享版实例列表

- 云服务：APIG（APIG）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/apigw/instances`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    optional    string    query    实例编号
  --instance_name
    optional    string    query    实例名称
  --limit
    optional    integer    query    每页显示的条目数量，条目数量小于等于0时，自动转换为20，条目数量大于500时，自动转换为500
  --offset
    optional    integer    query    偏移量，表示从此偏移量开始查询，偏移量小于0时，自动转换为0
  --status
    optional    string    query    实例状态：
    - Creating：创建中
    - CreateSuccess：创建成功
    - CreateFail：创建失败
    - Initing：初始化中
    - Registering：注册中
    - Running：运行中
    - InitingFailed：初始化失败
    - RegisterFailed：注册失败
    - Installing：安装中
    - InstallFailed：安装失败
    - Updating：升级中
    - UpdateFailed：升级失败
    - Rollbacking：回滚中
    - RollbackSuccess：回滚成功
    - RollbackFailed：回滚失败
    - Deleting：删除中
    - DeleteFailed：删除失败
    - Unregistering：注销中
    - UnRegisterFailed：注销失败
    - CreateTimeout：创建超时
    - InitTimeout：初始化超时
    - RegisterTimeout：注册超时
    - InstallTimeout：安装超时
    - UpdateTimeout：升级超时
    - RollbackTimeout：回滚超时
    - DeleteTimeout：删除超时
    - UnregisterTimeout：注销超时
    - Starting：启动中
    - Freezing：冻结中
    - Frozen：已冻结
    - Restarting：重启中
    - RestartFail：重启失败
    - Unhealthy：实例异常
    - RestartTimeout：重启超时
```

## 请求示例

1. 执行 `hcloud APIG ListInstancesV2/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud APIG ListInstancesV2/v2 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "instance_id": "value",
    "instance_name": "value",
    "limit": 1,
    "offset": 1,
    "status": "value"
  }
}
```

```bash
hcloud APIG ListInstancesV2/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  size
    integer    本次返回的列表长度
  total
    integer    满足条件的记录数
  instances.[N].id
    string    实例ID
  instances.[N].project_id
    string    实例所属租户ID
  instances.[N].instance_name
    string    实例名称
  instances.[N].status
    string    实例状态：
    - Creating：创建中
    - CreateSuccess：创建成功
    - CreateFail：创建失败
    - Initing：初始化中
    - Registering：注册中
    - Running：运行中
    - InitingFailed：初始化失败
    - RegisterFailed：注册失败
    - Installing：安装中
    - InstallFailed：安装失败
    - Updating：升级中
    - UpdateFailed：升级失败
    - Rollbacking：回滚中
    - RollbackSuccess：回滚成功
    - RollbackFailed：回滚失败
    - Deleting：删除中
    - DeleteFailed：删除失败
    - Unregistering：注销中
    - UnRegisterFailed：注销失败
    - CreateTimeout：创建超时
    - InitTimeout：初始化超时
    - RegisterTimeout：注册超时
    - InstallTimeout：安装超时
    - UpdateTimeout：升级超时
    - RollbackTimeout：回滚超时
    - DeleteTimeout：删除超时
    - UnregisterTimeout：注销超时
    - Starting：启动中
    - Freezing：冻结中
    - Frozen：已冻结
    - Restarting：重启中
    - RestartFail：重启失败
    - Unhealthy：实例异常
    - RestartTimeout：重启超时
    - Resizing：规格变更中
    - ResizeFailed：规格变更失败
    - ResizeTimeout：规格变更超时
  instances.[N].instance_status
    integer    实例状态对应编号
    - 1：创建中
    - 2：创建成功
    - 3：创建失败
    - 4：初始化中
    - 5：注册中
    - 6：运行中
    - 7：初始化失败
    - 8：注册失败
    - 10：安装中
    - 11：安装失败
    - 12：升级中
    - 13：升级失败
    - 20：回滚中
    - 21：回滚成功
    - 22：回滚失败
    - 23：删除中
    - 24：删除失败
    - 25：注销中
    - 26：注销失败
    - 27：创建超时
    - 28：初始化超时
    - 29：注册超时
    - 30：安装超时
    - 31：升级超时
    - 32：回滚超时
    - 33：删除超时
    - 34：注销超时
    - 35：启动中
    - 36：冻结中
    - 37：已冻结
    - 38：重启中
    - 39：重启失败
    - 40：实例异常
    - 41：重启超时
    - 42：规格变更中
    - 43：规格变更失败
    - 44：规格变更超时
  instances.[N].type
    string    实例类型
    
    默认apig
  instances.[N].spec
    string    实例规格：
    - BASIC：基础版实例
    - PROFESSIONAL：专业版实例
    - ENTERPRISE：企业版实例
    - PLATINUM：铂金版实例
    - BASIC_IPV6：基础版IPV6实例
    - PROFESSIONAL_IPV6：专业版IPV6实例
    - ENTERPRISE_IPV6：企业版IPV6实例
    - PLATINUM_IPV6：铂金版IPV6实例
  instances.[N].create_time
    integer    实例创建时间。unix时间戳格式。
  instances.[N].enterprise_project_id
    string    企业项目ID，企业账号必填
  instances.[N].eip_address
    string    实例绑定的弹性IP地址
  instances.[N].charging_mode
    integer    实例计费方式：
    - 0：按需计费
    - 1：[包周期计费](tag:hws,ctc)[暂未使用](tag:hws_hk,cmcc,DT,g42,hk_g42,hk_sbc,hk_tm,hws_eu,hws_ocb,OCB,sbc,tm,srg,ax)
  instances.[N].cbc_metadata
    string    [包周期计费订单编号](tag:hws,ctc)[计费订单编号参数暂未使用](tag:hws_hk,cmcc,DT,g42,hk_g42,hk_sbc,hk_tm,hws_eu,hws_ocb,OCB,sbc,tm,srg,ax)
  instances.[N].loadbalancer_provider
    string    实例使用的负载均衡器类型
    - lvs Linux虚拟服务器
    - elb 弹性负载均衡，elb仅部分region支持
  instances.[N].cbc_operation_locks.[N].lock_scene
    string    限制操作场景：
    - TO_PERIOD_LOCK：[按需转包周期场景锁，不允许进行删除、规格变更、按需转包周期等](tag:hws,ctc)[暂不支持](tag:hws_hk,cmcc,DT,g42,hk_g42,hk_sbc,hk_tm,hws_eu,hws_ocb,OCB,sbc,tm,srg,ax)
    - SPEC_CHG_LOCK：[包周期规格变更场景锁，不允许进行删除、规格变更等](tag:hws,ctc)[暂不支持](tag:hws_hk,cmcc,DT,g42,hk_g42,hk_sbc,hk_tm,hws_eu,hws_ocb,OCB,sbc,tm,srg,ax)
  instances.[N].cbc_operation_locks.[N].lock_source_id
    string    发起限制操作对象的标志
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "instances": [
    {
      "cbc_metadata": "CS2006301043A28NF:00301-734023-0--0",
      "charging_mode": 1,
      "create_time": 1585302825070,
      "eip_address": "xxx.xxx.xxx.xxx",
      "enterprise_project_id": "0",
      "id": "eddc4d25480b4cd6b512f270a1b8b341",
      "instance_name": "apig-Enterprise_Project_Pay-per-Use",
      "instance_status": 6,
      "project_id": "73d69ae0cfcf460190522d06b60f05ad",
      "spec": "PROFESSIONAL",
      "status": "Running",
      "type": "apig"
    },
    {
      "cbc_operation_locks": [
        {
          "lock_scene": "TO_PERIOD_LOCK",
          "lock_source_id": "CxxxxxxxxxxxM"
        }
      ],
      "charging_mode": 0,
      "create_time": 1594370987422,
      "eip_address": "xxx.xxx.xxx.xxx",
      "enterprise_project_id": "0",
      "id": "2e2d613c64094a4a94ad38e7ca30adee",
      "instance_name": "apig-autotest-apitest-nodelete",
      "instance_status": 6,
      "project_id": "73d69ae0cfcf460190522d06b60f05ad",
      "spec": "PROFESSIONAL",
      "status": "Running",
      "type": "apig"
    }
  ],
  "size": 2,
  "total": 2
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "APIC.7102",
  "error_msg": "Incorrect token or token resolution failed"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "APIC.7106",
  "error_msg": "No permissions to request for the method"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "APIC.9000",
  "error_msg": "Failed to request internal service"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
