# ShowSkillInfo

获取技能详情

- 云服务：HiLens（HiLens）
- 接口版本：v3
- 请求方式：`GET /v1/skill-market/skills/{{skill_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --skill_id
    required    string    path    技能ID
  --status
    optional    integer    query    技能审核状态状态，1表示审核通过，2表示审核不通过，0表示待审核
  --version
    optional    string    query    技能版本
```

## 请求示例

```bash
hcloud HiLens ShowSkillInfo/v3 --cli-profile=profileName --skill_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  sub_scenes
    string    技能应用场景
  app_template_id
    string    应用模板ID
  icon
    string    技能图标
  version_num
    integer    技能版本数量
  description
    string    技能描述
  product_info.[N]
    array<string>    计费编码信息
  type
    string    技能类别，分为standard和lite
  platform
    string    技能操作系统平台，其值为：Linux，Android， iOS， LiteOS，Windows
  self_dev_flag
    integer    自研标识，1表示是HiLens自研算法。
  measure_type
    string    计费类型，physical_src表示 src
  approval_result
    string    技能审核结果
  update_time
    string    更新时间，形如2022-06-30 17:22:48 GMT+08:00
  channel_limit
    integer    通道数
  publish_time
    string    发布时间
  resource_step_size
    integer    步长
  approval_time
    string    审批时间
  cloud_service_type
    string    云服务编码
  summary
    string    摘要
  test_status
    integer    测试状态
  chip
    string    芯片
  is_verify_model
    boolean    是否校验模型
  format
    string    技能类型，文件类型file，镜像类型iamge
  resource_type
    string    资源类别
  version
    string    技能版本
  measure_unit
    string    计费单位 qps 表示按qps收费，road表示技能路数instance 表示按实例收费
  tags.[N]
    array<string>    标签
  size
    integer    技能大小
  test_result
    string    测试结果
  install_times
    integer    安装次数
  privacy_policy.[N]
    array<string>    隐私条款
  name
    string    技能名字
  scenes.[N]
    array<string>    技能场景
  charge_model
    integer    计费模式
  resource_spec_code
    string    云服务资源编码
  skill_id
    string    技能Id
  developer
    string    开发者名字
  main_scenes
    string    主场景
  device_types.[N]
    array<string>    所支持的设备类别
  status
    integer    技能状态
  versions.[N]
    array<string>    技能版本号列表
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "skill": {
    "api_method": null,
    "api_url": null,
    "approval_result": "ok",
    "approval_time": "2022-06-30 17:30:32 GMT+08:00",
    "approver": "790e568fdbcb43d1add4e2af88e589cf",
    "channel_limit": 10000,
    "charge_model": 2,
    "chip": "Ascend 310",
    "cloud_service_type": null,
    "description": null,
    "developer": "EI_HiLens_w00384359_03",
    "device_types": [],
    "entry_file": "index.py",
    "format": "file",
    "icon": null,
    "install_times": 0,
    "is_verify_model": false,
    "main_scenes": "园区",
    "measure_type": "physical_src",
    "measure_unit": "qps",
    "name": "create26xDM",
    "platform": "Linux",
    "privacy_policy": [],
    "product_info": [],
    "publish_time": "2022-06-30 17:31:52 GMT+08:00",
    "resource_spec_code": null,
    "resource_step_size": 1,
    "resource_type": null,
    "scenes": [],
    "self_dev_flag": 1,
    "size": 1439,
    "skill_id": "c8544888b2444e0f84874641492baa46",
    "status": 1,
    "sub_scenes": "行人轨迹",
    "tags": [],
    "test_result": null,
    "test_status": 0,
    "type": "standard",
    "update_time": "2022-06-30 17:30:32 GMT+08:00",
    "version": "1.0.0",
    "version_num": 1,
    "versions": [
      "1.0.0"
    ]
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
