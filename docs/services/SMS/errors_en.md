# SMS (SMS) Error Codes

This file is the model error code table for all operations of the service SMS. The "Common Error Codes" section of each operation document references this file.

| Error Code | HTTP Status | Description | Solution |
| --- | --- | --- | --- |
| SMS.0007 | 400 | The Agent program is abnormal. | Contact technical support. |
| SMS.0201 | 400 | The source server's network is busy, and the API gateway cannot be connected. | Check the network between the source server and the API gateway. |
| SMS.0202 | 400 | AK/SK authentication failed. Ensure that the AK/SK pair is correct. | Check whether you are using the correct AK/SK pair for the target platform account and whether the account is frozen. |
| SMS.0203 | 400 | The connection from source server to the API gateway timed out. | Check the network between the source server and the API gateway. |
| SMS.0204 | 400 | Insufficient permissions. Cause: %s. Obtain the required permissions. | Obtain the required permissions by referring to "SMS.0204 Insufficient Permissions. Obtain the Required Fine-grained Permissions." |
| SMS.0205 | 400 | AK/SK authentication failed. The time or time zone of the source server is incorrect. | Change the system time or time zone on the source server. |
| SMS.0206 | 400 | Only x86 servers can be migrated. | Use another migration method. |
| SMS.0207 | 400 | KVM drivers are not available on the source server. | Install the KVM drivers. |
| SMS.0208 | 400 | Your service statement confirmation failed to be sent to SMS. | Check the network between the source server and the API gateway. |
| SMS.0210 | 400 | File %s could not be created on the target server. | Check the network and restart the migration task. |
| SMS.0211 | 400 | The certificate decryption key failed to be sent to the target server. | Check the network, restart the target server, and restart the migration task. |
| SMS.0212 | 400 | The Agent was restarted. Delete the current target server configuration and reconfigure the migration task. | Delete the target configuration and reconfigure the migration task. |
| SMS.0301 | 400 | Failed to send the network request. Cause: %s | Modify the proxy information. |
| SMS.0302 | 400 | Failed to resolve domain name%s. | Check whether the domain name is reachable. |
| SMS.0303 | 400 | Unable to access domain name %s. Cause: %s | Check whether the domain name is reachable. If it is not, rectify the fault by referring to "SMS.0303 Unable to access domain name". |
| SMS.0304 | 400 | TLS/SSL authentication failed during the network request. Cause: %s | Rectify the fault by referring to "SMS.0304 SSL/TLS authentication failed." |
| SMS.0401 | 400 | Failed to obtain the project ID. Cause: %s | Contact technical support. |
| SMS.0406 | 400 | Failed to obtain the image. Cause: %s. | Contact technical support. |
| SMS.0407 | 400 | Failed to obtain target server information. Cause: %s. | Contact technical support. |
| SMS.0408 | 400 | Failed to obtain details about target server %s. Cause: %s | Locate the root cause based on the returned error details and rectify the fault by referring to "Error Codes" in the ECS documentation. |
| SMS.0409 | 400 | Failed to obtain volume information of target server %s. Cause %s | Locate the root cause based on the returned error details and rectify the fault by referring to "Error Codes" in the ECS documentation. |
| SMS.0410 | 400 | Failed to obtain %s information of source server. Cause %s | Contact technical support. |
| SMS.0411 | 400 | Disk %s does not exist. | The disk has been deleted. Perform the migration again. |
| SMS.0412 | 400 | Target server %s does not exist. | The target server has been deleted. Perform the migration again. |
| SMS.0413 | 400 | Failed to query the region where the bucket locates. Cause: %s | Locate the root cause based on the returned error details and rectify the fault by referring to "Error Codes" in the OBS documentation. |
| SMS.0414 | 400 | Failed to copy logs from the customer's OBS bucket to the destination bucket. Cause: %s | Contact technical support. |
| SMS.0415 | 400 | Failed to obtain the target server specifications. Cause: %s | Locate the root cause based on the returned error details and rectify the fault by referring to "Error Codes" in the ECS documentation. |
| SMS.0416 | 400 | No VPC found. Cause: %s | Locate the root cause based on the returned error details and rectify the fault by referring to "Error Codes" in the VPC documentation. |
| SMS.0417 | 400 | No security group found. Cause: %s | Locate the root cause based on the returned error details and rectify the fault by referring to "Error Codes" in the VPC documentation. |
| SMS.0418 | 400 | No subnet found. Cause: %s | Locate the root cause based on the returned error details and rectify the fault by referring to "Error Codes" in the VPC documentation. |
| SMS.0419 | 400 | Failed to obtain the volume details of target server %s by calling the combined API. Cause: %s | Locate the root cause based on the returned error details and rectify the fault by referring to "Error Codes" in the ECS documentation. |
| SMS.0420 | 400 | Failed to obtain the disk details of the target server. Cause: %s | Locate the root cause based on the returned error details and rectify the fault by referring to "Error Codes" in the EVS documentation. |
| SMS.0421 | 400 | Failed to obtain the domain ID. Cause: %s | Locate the root cause based on the returned error details and rectify the fault by referring to "Error Codes" in the IAM documentation. |
| SMS.0422 | 400 | Failed to obtain the details about the VPC with the specified ID. | Locate the root cause based on the returned error details and rectify the fault by referring to "Error Codes" in the VPC documentation. |
| SMS.0423 | 400 | The VPC with the specified ID is abnormal. | Locate the root cause based on the returned error details and rectify the fault by referring to "Error Codes" in the VPC documentation. |
| SMS.0424 | 400 | The obtained list of disks on the target server has no content. | Locate the root cause based on the returned error details and rectify the fault by referring to "Error Codes" in the EVS documentation. |
| SMS.0425 | 400 | Failed to obtain the JSON configuration file. | Contact technical support. |
| SMS.0426 | 400 | Response body too long. Maximum length: %s | Modify the maximum length limit in the configuration file. |
| SMS.0501 | 400 | Failed to report the task progress to SMS. | Contact technical support. |
| SMS.0502 | 400 | Source server registration failed. Cause: %s | Obtain the required permissions based on the returned information or contact technical support. |
| SMS.0503 | 400 | Log upload failed. Cause: %s | Locate the root cause based on the returned error details and rectify the fault by referring to "Error Codes" in the OBS documentation. |
| SMS.0504 | 400 | Failed to obtain task details. Cause: %s | Start the task again or contact technical support. |
| SMS.0505 | 400 | Task %s not found. Check whether the task has been deleted. | Create a migration task again. |
| SMS.0506 | 400 | Failed to obtain template details. Template ID: %s | Contact technical support. |
| SMS.0507 | 400 | Source server details deleted. Register it with SMS again. | Register the source server with SMS again. |
| SMS.0508 | 400 | Failed to obtain commands from source server %s. Cause: %s | Restart the task. |
| SMS.0509 | 400 | The application failed to start because its side-by-side configuration is incorrect. | Contact technical support. |
| SMS.0510 | 400 | Failed to update the replication status to %s, Interface: %s %s, Error Cause: %s. | Restart the task. |
| SMS.0511 | 400 | Failed to obtain the private key. Cause: %s | Contact technical support. |
| SMS.0512 | 400 | Failed to update task details. | Restart the task. |
| SMS.0513 | 400 | Failed to add the subtask. | Contact technical support. |
| SMS.0514 | 400 | Failed to update source server information. Cause: %s | Restart the task. |
| SMS.0515 | 400 | Migration failed. Source disk information has changed. Delete target server configuration and restart the Agent. | Delete the target server configuration and restart the Agent. |
| SMS.0516 | 400 | Failed to execute the synchronization task because the I/O monitoring module failed to run. | Contact technical support. |
| SMS.0519 | 400 | Not enough space. Delete target configuration, restart Agent, and expand target partition. | Delete the target configuration, restart the Agent, and expand the target partition. |
| SMS.0520 | 400 | Failed to obtain the target server password. Cause: %s | Contact technical support. |
| SMS.0521 | 400 | Failed to obtain the certificate password. Cause: %s | Check the network connection, restart the target server, and restart the migration task. |
| SMS.0522 | 400 | The parameter contains invalid characters: %s | Check whether the JSON body of the API call is correct. |
| SMS.0601 | 400 | Target server creation failed. Cause: %s | Locate the root cause based on the returned error details and rectify the fault by referring to "Error Codes" in the ECS documentation. |
| SMS.0602 | 400 | VPC creation failed. Cause: %s | Locate the root cause based on the returned error details and rectify the fault by referring to "Error Codes" in the VPC documentation. |
| SMS.0603 | 400 | Security group creation failed. Cause: %s | Contact VPC technical support. |
| SMS.0604 | 400 | Failed to add the security group rule. Cause: %s | Contact VPC technical support. |
| SMS.0605 | 400 | Subnet creation failed. Cause: %s | Locate the root cause based on the returned error details and rectify the fault by referring to "Error Codes" in the VPC documentation. |
| SMS.0606 | 400 | No general-computing server flavors are available in this AZ. Select another flavor. | Select another flavor. |
| SMS.0607 | 400 | cloud-region.json does not contain details about the current region. | Check the destination region information. |
| SMS.0608 | 400 | Volume creation failed. Cause: %s | Locate the root cause based on the returned error details and rectify the fault by referring to "Error Codes" in the EVS documentation. |
| SMS.0804 | 400 | File upload failed. | Check whether the network is functional. |
| SMS.0805 | 400 | Failed to migrate partition %s to target server %s. | Handle the problem as instructed in the corresponding case. |
| SMS.0806 | 400 | Failed to synchronize partition %s to target server %s. | Handle the problem as instructed in the corresponding case. |
| SMS.0807 | 400 | Network error between source and target servers. | Fix the issue by referring to "SMS.0807 Network Error Between Source and Target Servers." |
| SMS.0808 | 400 | Failed to initialize sync task. Target disks not found. | Contact technical support. |
| SMS.1101 | 400 | Failed to start target server %s. | Try again later. Check whether your account has the permission to stop the ECS. |
| SMS.1102 | 400 | Failed to stop target server %s. | Try again later. Check whether your account has the permission to stop the ECS. |
| SMS.1103 | 400 | Failed to attach disk %s. Cause: %s | Ensure that the network is connected and try again. If the fault persists, rectify the fault by referring to "Why Can't I Attach My Disk to a Server?" in the EVS documentation. |
| SMS.1104 | 400 | Failed to detach disk %s. Cause: %s | Rectify the fault by referring to "SMS.1104 Failed to Detach Disk xxx" in the documentation. |
| SMS.1105 | 400 | Disk creation failed. Cause: %s | Rectify the fault by referring to "SMS.1105 Disk Creation Failed" in the documentation. |
| SMS.1106 | 400 | Failed to delete disk %s. Cause: %s | Rectify the fault by referring to "SMS.1106 Failed to Delete Disk ***" in the documentation. |
| SMS.1107 | 400 | Failed to upload the private key and certificate to target server %s. Cause: %s | Ensure that the source server can access the target server through SSH and check whether the agent image version is correct. |
| SMS.1108 | 400 | Failed to detach disk %s. | Refer to "SMS.1104 Failed to Detach disk xx" in the SMS documentation. |
| SMS.1109 | 400 | An exception occurred when the private key and certificate were uploaded to target server %s. | Contact technical support. |
| SMS.1110 | 400 | Failed to attach disk %s. | Contact technical support. Ensure stable network connectivity and retry the task. If the fault persists, rectify the fault by referring to "Why Can't I Attach My Disk to a Server?" in the EVS documentation. |
| SMS.1111 | 400 | Failed to start target server %s. Cause %s | Contact technical support. |
| SMS.1112 | 400 | Failed to stop target server %s. Cause: %s | Contact technical support. |
| SMS.1113 | 400 | Failed to reconfigure partition details on the target server. | Rectify the fault by referring to "SMS.1113 Failed to Reconfigure Partition Details on the Target Server" in the documentation. |
| SMS.1114 | 400 | Failed to send command to the target server. | Contact technical support. |
| SMS.1116 | 400 | Failed to set type for disk %s. Cause: %s | Wait and try again. If the issue persists, check whether the agent image version is correct. |
| SMS.1117 | 400 | Failed to generate the RSA key pair on the target server. | Wait and try again. If the issue persists, check whether the agent image version is correct. |
| SMS.1118 | 400 | Failed to query the content of file %s. | Contact technical support. |
| SMS.1119 | 400 | Failed to restart SSHD on the target server. | Contact technical support. |
| SMS.1120 | 400 | Failed to run the command on Windows. The cause is that the command or command parameter is empty. | Wait and try again. If the issue persists, check whether the agent image version is correct. |
| SMS.1201 | 400 | The specified service %s is not installed. | Contact technical support. |
| SMS.1202 | 400 | The agent image ID is empty. Create an agent image and perform the migration again. | Create an agent image according to the documentation and perform the migration again. |
| SMS.1203 | 400 | The source server memory is insufficient. | Close unneeded programs on the source server to release memory. |
| SMS.1204 | 400 | Failed to create a file on the source server. Cause: %s | Rectify the fault by referring to "SMS.1204 Failed to Create File on Source Server" in the documentation. |
| SMS.1205 | 400 | Failed to load WMI. Go to the official website to view the solution. | Rectify the fault by referring to "SMS.1205 Failed to Load WMI" in the documentation. |
| SMS.1301 | 400 | Failed to write partition information to the configuration file. | Ensure that the network connection is normal and try again. |
| SMS.1311 | 400 | Insufficient disks on the target server. | Add disks to the target server. |
| SMS.1312 | 400 | Partition failed. Disk: %s. Cause: %s | Wait and try again. If the issue persists, check whether the agent image version is correct. |
| SMS.1313 | 400 | Failed to create physical volume %s. Cause: %s | Wait and try again. If the issue persists, check whether the agent image version is correct. |
| SMS.1314 | 400 | Formatting failed. Partition: %s. Cause: %s | Wait and try again. If the issue persists, check whether the agent image version is correct. |
| SMS.1315 | 400 | Insufficient free space on the target partition %s. | Fix the issue by referring to "SMS.1315 Insufficient Free Space on the Target Partition xxxx." |
| SMS.1351 | 400 | A directory used as a mount point on the source server is full. | Fix the issue by referring to "SMS.1351: Mount Point /xxx Detected on the Source Server, Which Has No Free Space. Ensure that There Is at Least 5 MB of Space." |
| SMS.1401 | 400 | Failed to copy the I/O monitoring module. | Contact technical support. |
| SMS.1402 | 400 | The SSH client is not installed. Install the openssh-clients package and check the installation with ssh -V. | Rectify the fault by referring to "SMS.1402 SSH client not installed" in the documentation. |
| SMS.1403 | 400 | The grub file could not be found. Search for the file in the /boot directory. | Contact technical support. |
| SMS.1404 | 400 | The disk %s status is abnormal. The current status is %s, and the expected status is %s. | Check the target disk status. If the status is expected, try the task again. |
| SMS.1405 | 400 | Failed to obtain information about disk %s. Cause: %s | The network fluctuates or the ECS API responds slowly. Ensure stable network connectivity, wait for a while, and try the task again. Check whether the target disk exists and whether the target server information in the task is correct. If the disk does not exist or the information is incorrect, correctly configure the target server and perform the migration again. |
| SMS.1406 | 400 | Failed to obtain the EIP. Cause: %s | Check whether the EIP status is normal and whether the EIP has been modified or deleted. |
| SMS.1407 | 400 | Failed to obtain the target server specifications. Cause: %s | Contact technical support. |
| SMS.1408 | 400 | Failed to create a snapshot for disk %s. Cause %s. | Rectify the issue by referring to "SMS.1105 Disk creation failed" in the documentation. |
| SMS.1409 | 400 | Failed to delete snapshot %s. Cause: %s | Ensure stable network connectivity and retry the task later. If the error persists, check whether the disk snapshot can be deleted based on the failure cause and whether the disk snapshot exists or has been deleted. |
| SMS.1410 | 400 | Snapshot %s does not exist. | Ensure stable network connectivity and retry the task later. If the error persists, check whether the snapshot has been deleted. |
| SMS.1411 | 400 | Snapshot %s is in the %s state. | Ensure stable network connectivity and retry the task later. If the error persists, check whether the snapshot status is normal. |
| SMS.1412 | 400 | Snapshot %s rollback failed. Cause: %s | Ensure stable network connectivity and retry the task later. If the error persists, rectify the fault based on the returned error information or contact technical support. |
| SMS.1413 | 400 | Failed to obtain the status of snapshot %s. Cause: %s | Ensure stable network connectivity and retry the task later. If the error persists, rectify the fault based on the returned error information or contact technical support. |
| SMS.1414 | 400 | The migration module stopped abnormally and cannot synchronize data. | Rectify the fault by referring to "SMS.1414 The migration module stops abnormally and cannot synchronize data" in the documentation. |
| SMS.1415 | 400 | Failed to load the I/O monitoring module. | Rectify the issues by referring to "SMS.1902 Failed to Start the I/O Monitoring Module" in the documentation. |
| SMS.1416 | 400 | Failed to tag server %s. Cause: %s | Ensure stable network connectivity and retry the task later. If the error persists, rectify the fault based on the returned error information or contact technical support. |
| SMS.1417 | 400 | Failed to perform operation %s on the server. Cause: %s | Ensure stable network connectivity and retry the task later. If the error persists, rectify the fault based on the returned error information or contact technical support. |
| SMS.1423 | 400 | Failed to obtain the DNS server information. Cause: %s | Check the DNS configuration on the source server. |
| SMS.1501 | 400 | The OS is not supported. | Check whether the source OS is supported based on the compatibility list. |
| SMS.1502 | 400 | The VM %s status is abnormal. The expected status is %s. | Check the status of the target server. If the status is expected, wait and try again. |
| SMS.1503 | 400 | Disk %s is not the system boot disk. | SMS considers the first disk as the system disk by default. Adjust the disk attachment order. |
| SMS.1504 | 400 | The sizes of disks on the target server do not match those on the source server. | Ensure that the disks on the source server match those on the target server. |
| SMS.1505 | 400 | The boot partition was not found. | Check whether the system disk on the source server is correctly attached. |
| SMS.1506 | 400 | The boot disk was not found. | Check whether the disks on the source server are correctly attached. |
| SMS.1507 | 400 | The system partition was not found. | Check whether the system partition on the source server is correctly mounted. |
| SMS.1508 | 400 | The mount point, partition, or disk information written in the custom disk configuration file was not found. | Check the disk configuration file. |
| SMS.1509 | 400 | The custom disk configuration file is not feasible. | Check the disk configuration file. |
| SMS.1510 | 400 | Failed to configure advanced option %s. Cause: %s | Check and modify the settings. |
| SMS.1511 | 400 | Failed to verify data consistency. Cause: %s | Reconfigure and execute the task, or contact technical support. |
| SMS.1701 | 400 | The installed Agent cannot migrate the server to this region. Install the latest Agent. | The installed Agent cannot migrate the server to this region. Install the latest Agent. |
| SMS.1702 | 400 | An error occurred during the conversion of the string to JSON. | Reconfigure and execute the task, or contact technical support. |
| SMS.1801 | 400 | The migration or synchronization failed. | Contact technical support. |
| SMS.1802 | 400 | The migration or synchronization task is suspended. | Contact technical support. |
| SMS.1805 | 400 | The migration or synchronization task failed because memory allocation on the target server failed. | Contact technical support. |
| SMS.1807 | 400 | Failed to connect to the target server. Check whether its IP address %s is reachable and confirm that port 8900 is enabled. | Contact technical support. |
| SMS.1901 | 400 | The Agent could not read disk information. | Rectify the issue by referring to "SMS.1901 Agent could not read disk information" in the documentation. |
| SMS.1902 | 400 | Failed to start the I/O monitoring module. | Rectify the issue by referring to "SMS.1902 Failed to start the I/O monitoring module" in the documentation. |
| SMS.1903 | 400 | Failed to query valid block data. | Try the task again or contact technical support. |
| SMS.1904 | 400 | Failed to create a snapshot for the Windows server. | Rectify the issue by referring to "SMS.1904 Failed to create a snapshot for the Windows server" in the documentation. |
| SMS.1905 | 400 | Failed to read the volume information. | Try the task again or contact technical support. |
| SMS.1907 | 400 | The Agent failed to send the command. | Try the task again or contact technical support. |
| SMS.1908 | 400 | The Agent failed to transmit data. | Try the task again or contact technical support. |
| SMS.1909 | 400 | Data compression failed. | Try the task again or contact technical support. |
| SMS.1910 | 400 | Failed to obtain the I/O monitoring data. | Try the task again or contact technical support. |
| SMS.1911 | 400 | Failed to read the boot sector. | Try the task again or contact technical support. |
| SMS.1913 | 400 | Failed to check I/O monitoring disks. | Rectify the issues by referring to "SMS.1913 Failed to check I/O monitoring disks" in the documentation. |
| SMS.2003 | 400 | The volume reconfiguration failed. | Try the task again or contact technical support. |
| SMS.2004 | 400 | Failed to back up volume sector details on the target server. | Try the task again or contact technical support. |
| SMS.2007 | 400 | Failed to write data to disks on the target server. | 1. Ensure that the disks on the target server are at least as large as those on the source server. If you expand the source server's disks or add new ones after the Agent is registered, register the Agent again and create a new migration task.
2. Out-of-bounds write may occur on the target server. Ensure that each disk on the target server is 1 GB larger than the paired disk on the source server. |
| SMS.2009 | 400 | Data decompression failed. | Try the task again or contact technical support. |
| SMS.2011 | 400 | Failed to receive data. | Try the task again or contact technical support. |
| SMS.2012 | 400 | Failed to read or parse the volume information from the configuration file. | Try the task again or contact technical support. |
| SMS.2013 | 400 | Failed to open the disk. | Try the task again or contact technical support. |
| SMS.2014 | 400 | Failed to hide the partition information. | Try the task again or contact technical support. |
| SMS.2015 | 400 | Failed to restore the partition information. | Try the task again or contact technical support. |
| SMS.2016 | 400 | Drive letter restoration failed. | Try the task again or contact technical support. |
| SMS.2017 | 400 | Failed to traverse all volumes. | Try the task again or contact technical support. |
| SMS.2018 | 400 | Failed to read the boot sector of the volume. | Try the task again or contact technical support. |
| SMS.2101 | 400 | Registry modification failed on Windows. | Try the task again or contact technical support. |
| SMS.2102 | 400 | Failed to modify the device information on Windows. | Try the task again or contact technical support. |
| SMS.2103 | 400 | Failed to set active partitions on Windows. | Try the task again or contact technical support. |
| SMS.2104 | 400 | Failed to modify BCD configuration on Windows. | Try the task again or contact technical support. |
| SMS.2105 | 400 | Failed to modify the boot configuration file on Windows. | Try the task again or contact technical support. |
| SMS.2106 | 400 | Check disk failed when modifying Windows server configurations. | Contact technical support. |
| SMS.2201 | 400 | Failed to clear disk information during the partitioning and formatting on Windows. | Log in to the target server, run the diskpart clean command, and analyze the error cause based on the command output. |
| SMS.2202 | 400 | Failed to convert the format of disk %s during the partitioning and formatting on Windows. | 1. Go to the config directory in the Agent installation directory on drive C.
2. Change the value of target.disk.pci.mapping in the g-property.cfg file in the directory to False.
3. Delete the disk_mapping.record file from the directory.
4. Delete the target configuration and reconfigure the migration task. |
| SMS.2203 | 400 | Failed to create partition %s during the partitioning and formatting on Windows. | You can try the following solutions:
1.    Restart the target server and retry the migration.
2.    Re-attach the faulty disk, log in to the target server, manually delete the faulty partition on the Disk Management page, and retry the migration. |
| SMS.2204 | 400 | Failed to format partition %s on Windows. | Try the task again or contact technical support. |
| SMS.2205 | 400 | Failed to update the partition information on Windows. | Try the task again or contact technical support. |
| SMS.2301 | 400 | Failed to start ntcldst. | Try the task again or contact technical support. |
| SMS.2802 | 400 | Failed to connect to the target server. Check whether its IP address %s is reachable and port 8899 is enabled. | Rectify the issue by referring to "SMS.2802 Failed to Connect to the Target Server. Check Whether Its IP Address Is Reachable and Port 8899 Is Enabled" in the documentation. |
| SMS.3101 | 400 | Failed to modify the configuration file on the target server. Cause: %s | Create an ECS that uses the same or similar OS as the source server, overwrite the /etc/default/grub file on the target server with the content of the file on the ECS, and try the task again. |
| SMS.3102 | 400 | Failed to modify the initrd file on the target server. Cause: %s | Try the task again or contact technical support. |
| SMS.3103 | 400 | Failed to rebuild the bootloader on the target server. Cause: %s | The /usr/lib/grub/i386-pc directory does not exist on the source server. Contact technical support. |
| SMS.3104 | 400 | Failed to read /etc/fstab on the source server. Cause: %s | Failed to read /etc/fstab on the source server. Restore the /etc/fstab file on the source server and try again. |
| SMS.3105 | 400 | The fstab record %s is invalid. | Try the task again or contact technical support. |
| SMS.3202 | 400 | Failed to create volume group %s. Cause: %s | Try the task again or contact technical support. |
| SMS.3203 | 400 | Failed to create logical volume %s. Cause: %s | Try the task again or contact technical support. |
| SMS.3204 | 400 | Failed to create swap partition %s. Cause: %s | Try the task again or contact technical support. |
| SMS.3205 | 400 | Failed to mount partition %s to directory %s. Cause: %s | Rectify the issue by referring to "SMS.3205 Failed to Mount Partition XXX to Directory XXX" in the documentation. |
| SMS.3206 | 400 | Failed to query the UUID of the partition on the target server. Cause: %s | 1. Check whether the disk is correctly mounted.
2. Check whether the file system is supported for migration.
3. Retry the task or contact technical support. |
| SMS.3207 | 400 | Failed to create file %s on the target server. Cause: %s | Check whether the disk space is insufficient or contact technical support. |
| SMS.3208 | 400 | Failed to write file %s on the target server. Cause: %s | Check whether the disk space is insufficient or contact technical support. |
| SMS.3209 | 400 | Failed to assign execution permission to the script on the target server. Cause: %s | Check whether the security group or firewall of the remote server has restrictions. |
| SMS.3210 | 400 | Failed to format partition %s to %s. Cause: %s | Check whether the security group or firewall of the remote server has restrictions. |
| SMS.3300 | 400 | Failed to read the configuration file for Linux block-level migration. | Download the latest Agent. |
| SMS.3301 | 400 | Failed to load the SSL certificate. | Create a migration task again. |
| SMS.3401 | 400 | Download of RSA public and private keys failed. HTTP Status Code: %s | Ensure stable network connectivity and retry the task, or contact technical support. |
| SMS.3402 | 400 | Download of RSA public and private keys failed. | Ensure stable network connectivity and retry the task, or contact technical support. |
| SMS.3802 | 400 | Failed to establish an SSH connection with the target server. | Rectify the issue by referring to "SMS.3802 Failed to establish an SSH connection with the target server" in the documentation. |
| SMS.3803 | 400 | The connection to the target server failed because an error occurred during the public key verification on the target server. | Rectify the issue by referring to "SMS.3803 The connection to the port 22 of target server failed because an error occurred during the public key verification on the target server" in the documentation. |
| SMS.3804 | 400 | The connection to the target server failed due to invalid connection credentials. | Rectify the issue by referring to "SMS.3804 The connection to the port 22 of target server failed due to invalid connection credentials" in the documentation. |
| SMS.3805 | 400 | The connection to the target server timed out. | Rectify the issue by referring to "SMS.3805 The connection to the port 22 of target server timed out" in the documentation. |
| SMS.3806 | 400 | The connection to the target server was rejected. | Rectify the issue by referring to "SMS.3806 The connection to the port 22 of target server was rejected" in the documentation. |
| SMS.3807 | 400 | Failed to decompress file %s. | Check whether the disk space is insufficient or contact technical support. |
| SMS.3808 | 400 | Failed to ping the target server. Check whether the ICMP port is enabled. | Ensure stable network connectivity and retry the task, or contact technical support. |
| SMS.3809 | 400 | Failed to replace the RSA certificate on the target server. | Ensure stable network connectivity and retry the task, or contact technical support. |
| SMS.5101 | 400 | Agent installation failed. | 1. The Agent for Windows could not be launched by double-clicking.
Right-click SMS-Agent-py*.exe and view the properties. Select Unlock.
2. The Agent installation failed because files failed to be written.
Ensure that there is at least 500 MB of free space on drive C for installing the Agent. This requirement also applies to the Agent for Linux. Ensure that sufficient space is available for decompressing the Agent package to avoid errors during extraction. |
| SMS.5102 | 400 | Agent startup failed because the noexec permission is unavailable on /tmp in Linux. | Rectify the issue by referring to "SMS.5102 Agent startup failed because the noexec permission is unavailable on /tmp in Linux" in the documentation. |
| SMS.5103 | 400 | Agent startup failed due to insufficient space on /tmp in Linux. | Check whether the /tmp folder exists. If it does not, create the folder. If it does, increase the size of the /tmp folder. |
| SMS.5104 | 400 | Failed to paste AK or SK. | Restart the Agent. |
| SMS.5105 | 400 | Agent startup failed. Insufficient permissions to add files to or delete files from the root directory. | Rectify the issue by referring to "Agent Startup Failed. Insufficient Permissions to Add Files to or Delete Files from root" in the documentation. |
| SMS.5106 | 400 | Internal error. Failed to create a temporary directory. | Run the Agent as an administrator. |
| SMS.5107 | 400 | The file to be written could not be opened. | Try the task again or contact technical support. |
| SMS.5108 | 400 | Failed to execute df -TH. | Rectify the issue by referring to "SMS.5108 Failed to execute df -TH" in the documentation. |
| SMS.5109 | 400 | The application failed to start because its side-by-side configuration is incorrect. | Rectify the issue by referring to "SMS.5109 The application cannot be started due to incorrect parallel configuration" in the documentation. |
| SMS.5110 | 400 | The Agent for Windows could not be launched by double-clicking. | Unlock the file and try again. |
| SMS.5111 | 400 | Agent startup failed. Multiple volume groups were found with the same name. | Try the task again or contact technical support. |
| SMS.5112 | 400 | The main program linuxmain of the Agent could not run. | For details, see "SMS.5112 Agent main program linuxmain could not run" in the documentation. |
| SMS.5113 | 400 | Checking %s on Linux timed out. | For details, see "SMS.5113 Checking %s on Linux timed out" in the documentation. |
| SMS.5301 | 400 | Booting with GRUB failed. | Reinstall the GRUB bootloader. |
| SMS.5302 | 400 | Failed to install the KVM drivers. | Uninstall the Xen drivers and install the KVM drivers. |
| SMS.5401 | 400 | Disks of the Windows target server are offline. | This issue may be caused by the disk online policy. Contact technical support. |
| SMS.5402 | 400 | Network error on the target server running Windows Server 2003. | Use another migration method. |
| SMS.5403 | 400 | The migration progress is stuck or too slow. | For details, see "Why the Migration Progress Is Suspended or Slow?" in the documentation. |
| SMS.5404 | 400 | After the CentOS 6.x migration is complete, the target server cannot connect to the Internet. | Check whether the dhclient command is missing in the system. If it is missing, the IP address cannot be dynamically obtained. In this case, configure a static IP address for the target server to enable Internet connectivity. |
| SMS.5601 | 400 | The disk usage changes greatly after migration. | Compare the source and target servers or contact technical support. |
| SMS.5602 | 400 | The time on the Linux server is incorrect after migration. | Refer to "What Do I Do If the Linux Source Server's Clocks Are Not Synchronized to the Target Server?" in the documentation. |
| SMS.5603 | 400 | The Windows server cannot access the Internet after the migration. | Refer to "Why Can't a Windows Target Server Access the Internet After the Migration Is Complete?" in the documentation. |
| SMS.5604 | 400 | The MySQL service on the target server cannot be started. | Refer to "How Do I Troubleshoot a MySQL Startup Failure on the Target Server After the Migration?" in the documentation. |
| SMS.5605 | 400 | After the migration is complete, the target server starts and the System Recovery Options window is displayed. | Refer to "Why Is the System Recovery Options Window Displayed When the Target Server Is Started?" in the documentation. |
| SMS.5606 | 400 | The Windows system cannot be started because the Xen drivers are abnormal. | Delete the Xen drivers and synchronize data again. |
| SMS.6000 | 400 | Service error. | Contact technical support. |
| SMS.6001 | 400 | The source name is empty. | The source server name must be specified. |
| SMS.6002 | 400 | A source server name can contain 1 to 64 characters. | A source server name can contain 1 to 64 characters. |
| SMS.6003 | 400 | Only letters, digits, underscores (_), hyphens (-), and periods (.) are allowed. | Only letters, digits, underscores (_), hyphens (-), and periods (.) are allowed. |
| SMS.6004 | 400 | The subtask name is invalid. | Enter a valid subtask name. |
| SMS.6005 | 400 | The source server status is not expected. | Check the task status, restart SMS Agent, and restart the task. |
| SMS.6006 | 400 | The format of the source platform information is incorrect. | Restart the SMS Agent. |
| SMS.6010 | 400 | The request body is not in JSON format. | Set the request body as required. |
| SMS.6011 | 400 | The JSON in the request body is invalid. | Set the request body as required. |
| SMS.6012 | 400 | The request body is empty. | Set the request body as required. |
| SMS.6013 | 400 | Request parameters are incomplete. | Add all required request parameters. |
| SMS.6014 | 400 | The request body is too long. | Modify the request parameters. |
| SMS.6015 | 400 | The request header is missing. | Add a request header. |
| SMS.6016 | 400 | The header type must be application/json. | Ensure that the request header type is application/json. |
| SMS.6020 | 400 | The command name is missing. | Ensure stable network connectivity and retry the task, or contact technical support. |
| SMS.6021 | 400 | The command provided by the client is inconsistent with that on the server. | Enter the command from the server correctly. |
| SMS.6022 | 400 | The format of "result" is incorrect. | Set "result" in the correct format. |
| SMS.6023 | 400 | The format of "result_detail" is incorrect. | Set "result_detail" in the correct format. |
| SMS.6030 | 400 | The source server ID is invalid. | Enter a correct source server ID. |
| SMS.6031 | 400 | The target server information is missing. | Enter the required target server information. |
| SMS.6032 | 400 | The parameter "vm_id" is missing from the target server parameters. | Add the target server ID. |
| SMS.6033 | 400 | The disk information is missing from the target server parameters. | Add disk information of the target server. |
| SMS.6034 | 400 | The region name is invalid. | Enter a valid region name. |
| SMS.6035 | 400 | The request body does not contain a domain ID. | Add a domain ID. |
| SMS.6101 | 400 | The migration progress is out of range. | Enter an integer from 0 to 100. |
| SMS.6102 | 400 | Parameters do not meet the JSON format requirements. | Check whether the JSON format requirements are met. |
| SMS.6103 | 400 | The disk ID is missing. | Enter a disk ID. |
| SMS.6104 | 400 | The volume name is missing. | Enter a volume name. |
| SMS.6105 | 400 | The volume size information is missing or invalid. | Enter a valid volume size. |
| SMS.6106 | 400 | Failed to obtain migration progress. | Ensure stable network connectivity and retry the task, or contact technical support. |
| SMS.6301 | 400 | Database read or write error. | An exception occurred during network request parameter verification. Keep the network connection normal and retry the task, or contact technical support. |
| SMS.6302 | 400 | No rate limiting information related the task was found. | Reset the rate limit. |
| SMS.6303 | 400 | The Agent version is too early. Download the latest Agent. | Download the latest Agent. |
| SMS.6304 | 400 | Obtaining the configuration information failed. | Ensure stable network connectivity and retry the task, or contact technical support. |
| SMS.6305 | 400 | QoS module at the source server is malfunctioning, thereby precluding the execution of rate limiting. | Ensure that the source QoS module is normal, and then perform rate limiting again. Retry the operation. |
| SMS.6401 | 400 | The encoding mode is not supported. | Use a correct encoding mode. |
| SMS.6402 | 400 | The algorithm does not exist. | Ensure that the parameters for accessing the API are correct. |
| SMS.6403 | 400 | The string cannot be evenly divided into the specified length. | Internal server error. Contact technical support. |
| SMS.6404 | 400 | An error occurred during integer conversion. | An exception occurred during network request parameter verification. Keep the network connection normal and retry the task, or contact technical support. |
| SMS.6405 | 400 | Invalid time format. | Check the time format. |
| SMS.6407 | 400 | The quota is insufficient. Please use MgC. | Use MgC for migration. |
| SMS.6501 | 400 | You can add up to 1,000 source servers. | Delete the source servers that have been migrated. |
| SMS.6502 | 400 | Environment check cannot be performed on the source server in the CHECKING state. | Try the task again or contact technical support. |
| SMS.6503 | 400 | The source server OS version cannot be obtained. | Provide a correct source OS type. |
| SMS.6504 | 400 | The source server OS version or firmware type is not supported. | Check the compatibility list. |
| SMS.6505 | 400 | The source server firmware failed the check. It must be BIOS or UEFI. | Use another migration method. |
| SMS.6506 | 400 | Failed to obtain the number of source server CPUs. | Failed to obtain the number of CPUs. Restart the SMS Agent or contact technical support. |
| SMS.6507 | 400 | Failed to open the system directory. | Try the task again or contact technical support. |
| SMS.6508 | 400 | The disk format on the source server is not supported. Only GPT and MBR are supported. | Use another migration method. |
| SMS.6509 | 400 | File systems on the source server are not supported. | Use another migration method. |
| SMS.6510 | 400 | The source server OS is an OEM system. | You need to activate the system after migration. |
| SMS.6511 | 400 | The source end lacks necessary driver files. | Refer to "SMS.6511 The source server lacks driver files" in the documentation. |
| SMS.6512 | 400 | The system services required for the migration are not running properly. | Try the task again or contact technical support. |
| SMS.6513 | 400 | Administrator permissions are not granted. | Check whether the current account on the source server has the administrator permissions. |
| SMS.6514 | 400 | The memory size could not be obtained. | Restart the SMS Agent or contact technical support. |
| SMS.6515 | 400 | Paravirtualized source servers are not supported. | Use another migration method. |
| SMS.6516 | 400 | Only Linux servers using GRUB are supported. | Check whether the Linux boot mode is GRUB. |
| SMS.6517 | 400 | rsync is not installed on the source server. | Install rsync on the source server. |
| SMS.6518 | 400 | Raw devices are not supported. | Use another migration method. |
| SMS.6519 | 400 | No disk information is available. | Restart the SMS Agent or contact technical support. |
| SMS.6520 | 400 | The source server is not available. | Fix the issue by referring to "SMS.6520 The Source Server Is Not Available." |
| SMS.6521 | 400 | Token authentication failed. | Use the correct token. |
| SMS.6522 | 400 | X-Auth-Token was not found in the request header. | Add X-Auth-Token to the request header. |
| SMS.6523 | 400 | You do not have the permission to use SMS. | Ensure that you have the sms_administrator permissions. |
| SMS.6524 | 400 | This operation is restricted to OBT users. | Apply for the OBT. |
| SMS.6525 | 400 | The account or resource is frozen or restricted. Check the account balance and status. | Ensure that the account status is normal and the account balance is sufficient. |
| SMS.6526 | 400 | The available quota is insufficient to complete the target server cloning operation. | Increase the cloud server quota. |
| SMS.6527 | 400 | The current resource does not belong to the current user. | Check the resources of the current user. |
| SMS.6528 | 400 | Users who have not completed real-name authentication cannot call SMS APIs. | Complete real-name authentication first. |
| SMS.6529 | 400 | Accounts in arrears, with an insufficient balance, or with security risks cannot invoke the SMS APIs. | Ensure that the account status is normal and the account balance is sufficient. |
| SMS.6530 | 400 | The source server's IP address is invalid. | Enter a correct source server IP address. |
| SMS.6531 | 400 | The boot partition does not exist. | Check whether the boot partition of the source server exists. |
| SMS.6532 | 400 | The system disk must be on the first disk. | Check whether the system disk is on the first disk. |
| SMS.6533 | 400 | VSS was not found on the source server. | Check whether VSS has been installed and started. |
| SMS.6534 | 400 | The system directory information is empty. | Restart the SMS Agent or contact technical support. |
| SMS.6535 | 400 | Automatic creation of target servers is not supported for source servers booted with UEFI. | Create a target server booted with UEFI manually and use it as the target server. |
| SMS.6536 | 400 | The source server runs Windows Server 2003. It may experience network exceptions after migration. | Upgrade the system and perform the migration. |
| SMS.6537 | 400 | The system disk is larger than 1 TB. | Downsize the source system disk. |
| SMS.6538 | 400 | The new partition or logical volume size is less than the used space size. | Ensure that the new partition or logical volume size is at least 1 GB larger than the used space size. |
| SMS.6539 | 400 | The disk space is less than the total size of all partitions. | The disk space is less than the total size of all partitions. |
| SMS.6540 | 400 | Partitions on Windows target servers cannot be downsized. | Resize the disks and partitions on the source server and restart the Agent |
| SMS.6541 | 400 | The size of the volume group is smaller than the total size of all logical volumes. | Downsize logical volumes or contact technical support. |
| SMS.6542 | 400 | Your account has been frozen. | Unfreeze your account. |
| SMS.6543 | 400 | The total amount of data to be migrated exceeds 1 TB. The migration and synchronization may be slow. | Continue the migration after confirming risks. |
| SMS.6544 | 400 | The migration network is in poor conditions. | Continue the migration after confirming risks. |
| SMS.6547 | 400 | Excessive read/write latency has been detected for the source disks. It may slow down the migration or synchronization. | Optimize the disk performance. |
| SMS.6548 | 400 | The migration network performs poorly. It may slow down the migration or synchronization. | Optimize the network performance. |
| SMS.6560 | 400 | Failed to obtain the project-level token. | The token is called unexpectedly and may pose security risks. Contact technical support. |
| SMS.6561 | 400 | The target server is not booted with UEFI. Create a target server using the image whose boot mode is UEFI. | Create a target server using an UEFI image. |
| SMS.6562 | 400 | Failed to obtain target server IP address. | Refer to "SMS.6564: Component i386-pc not found on source server. For solution, see SMS API Reference." in the documentation. |
| SMS.6601 | 400 | Invalid OS type. | Set "os_type" by referring to the SMS API Reference. |
| SMS.6602 | 400 | Invalid target server EIP. | Enter an IP address in the correct format. |
| SMS.6603 | 400 | The connection to SMS was lost. | Re-establish the connection between the source server and SMS. For details, see "Migration Network" in SMS FAQs. |
| SMS.6604 | 400 | Failed to obtain ACL or firewall details for the target server. | Network request error. Retry the task later or contact technical support. |
| SMS.6605 | 400 | The ACL or security group settings are incorrect. | Modify the ACL or security group settings. |
| SMS.6610 | 400 | The task type does not match the source server OS. | Check whether the task type matches the source server OS. |
| SMS.6611 | 400 | Insufficient partition space. | Increase the partition space. |
| SMS.6612 | 400 | Invalid partition size. The partition size must be an integer multiple of 1 MB. | Enter a valid partition size. |
| SMS.6613 | 400 | 33 MB space must be reserved for disks in GPT format. | Reserve 33 MB of space for GPT disks. |
| SMS.6614 | 400 | The target disk space must be greater than the total space of all partitions. | Increase the target disk space. |
| SMS.6615 | 400 | The target server has been used in a migration task. | Change another server. |
| SMS.6616 | 400 | Block-level migration is not supported for the current OS release. | Use another migration method. |
| SMS.6617 | 400 | Block-level migration is not supported for the current kernel release. | Use another migration method. |
| SMS.6618 | 400 | Failed to obtain kernel details. | Try the task again or contact technical support. |
| SMS.6619 | 400 | The disk encryption key is unavailable. | Check whether the key status is normal and ensure that the AES_256 encryption algorithm is used. |
| SMS.6620 | 400 | Key %d is not enabled. | Check the key status. |
| SMS.7101 | 400 | The template does not exist. | Check whether the template exists. |
| SMS.7111 | 400 | All tasks associated with this template must be deleted first. | Delete the associated tasks first. |
| SMS.7112 | 400 | Duplicate template name. | Change the template name. |
| SMS.7113 | 400 | The maximum number of templates is reached. | Go to the SMS console and delete unneeded migration templates. |
| SMS.7301 | 400 | The specified migration template does not exist. | Check whether the migration template exists. |
| SMS.7303 | 400 | The default project cannot be deleted. | The specified migration template does not exist. Check whether the migration template exists. |
| SMS.7304 | 400 | The default migration template does not exist. | Create a migration template and set it as the default one. |
| SMS.7311 | 400 | All source servers associated with the migration project must be deleted first. | Delete all associated source servers first. |
| SMS.7312 | 400 | Duplicate migration project name. | Change the migration project name. |
| SMS.7313 | 400 | The default migration project already exists. | The specified migration template already exists. Use another template. |
| SMS.7321 | 400 | The region name in the template is inconsistent with that in the migration project. | Try the task again or contact technical support. |
| SMS.7501 | 400 | Failed to generate the application ID. | Try the task again or contact technical support. |
| SMS.7601 | 400 | There is a task on the source server, and the server cannot be deleted. | Try the task again or contact technical support. |
| SMS.7602 | 400 | The specified source server does not exist. | Check whether the source server exists. |
| SMS.7604 | 400 | Failed to generate the source server ID. | Restart the SMS Agent or contact technical support. |
| SMS.7605 | 400 | The server has been set as the target server in another migration task. Select another server or delete the migration task associated with the server. | Select another server or delete the migration task associated with the server. |
| SMS.7606 | 400 | No migration task runs on the source server. | The migration task was deleted unexpectedly. Restart the Agent on the source server and reconfigure the migration task. |
| SMS.7703 | 400 | The task does not exist. | Check whether the task exists. |
| SMS.7705 | 400 | An error occurred during JSON file processing for task creation. | The network request parameters are incorrect. Keep the network connection normal and retry the task, or contact technical support. |
| SMS.7706 | 400 | Task update failed. | Network request error. Retry the task or contact technical support. |
| SMS.7707 | 400 | The Agent version does not support log upload. | Ensure that the Agent version is 25.2.0 or later. |
| SMS.7711 | 400 | Invalid task name. | Enter a valid task name. |
| SMS.7712 | 400 | Invalid task type. | Enter a valid task type. |
| SMS.7713 | 400 | Only tasks in the "Ready for next", "Paused", or "Error" state can be started. | Change the task status. |
| SMS.7714 | 400 | Only running tasks can be paused. | Change the task status. |
| SMS.7715 | 400 | Only tasks in the "Finished" state or in the "Continuous synchronization" stage can be synchronized. | Change the task status. |
| SMS.7716 | 400 | Logs can be collected only after the current log collection is completed. | Wait until the current log collection is complete. |
| SMS.7717 | 400 | Logs can be collected after the migration task is started. | Start the task first. |
| SMS.7718 | 400 | Only tasks in the "Synchronization failed" state can be rolled back. | Change the task status. |
| SMS.7719 | 400 | Tasks in current state cannot be deleted. | Change the task status. |
| SMS.7721 | 400 | Only target servers in tasks in the "Continuous synchronization" state can be cloned or launched. | Change the task status. |
| SMS.7722 | 400 | Only tasks where the target servers have successfully launched can be restarted. | Check whether the target server for the task has been launched successfully. |
| SMS.7723 | 400 | Failed to delete the task. Ensure that the Agent is connected. | Ensure that the Agent is connected. |
| SMS.7724 | 400 | No project ID found. | An exception occurred during the verification of task parameters. Restart the Agent on the source server and reconfigure the migration task, or contact technical support. |
| SMS.7725 | 400 | No region information found. | Try the task again or contact technical support. |
| SMS.7726 | 400 | Failed to update the migration status or stage for the source server. The request body lacks the "copystate" or "migrationcycle" field. | Add the "copystate" or "migrationcycle" field to the request body. |
| SMS.7727 | 400 | Failed to update the migration status or stage for the source server. The "copystate" or "migrationcycle" field in the request body is empty. | Specify a value for "copystate" or "migrationcycle" in the request body. |
| SMS.7728 | 400 | Failed to update the migration status or stage for the source server. Fields copystate and migrationcycle do not match. | Set copystate and migrationcycle according to the following rules:
-  If the value of migrationcycle is checking, the value of copystate can be unavailable or waiting.
-  If the value of migrationcycle is setting, the value of copystate can be waiting, premigready, premiging, premiged or premigfailed
-  If the value of migrationcycle is replicating, the value of copystate can be init, replicate, deleting, stopping, error or stopped
-  If the value of migrationcycle is syncing, the value of copystate can be syncing, cloning, deleting, stopping, error or stopped.
-  If the value of migrationcycle is cutovering, the value of copystate can be cutovering, deleting, stopping, error or stopped.
-  If the value of migrationcycle is cutovered, the value of copystate can be finished, deleting, stopping, error or stopped. |
| SMS.8017 | 400 | No cloned server for this migration task. | Contact technical support. |
| SMS.8101 | 400 | Failed to stop the target server. | Try the task again or contact technical support. |
| SMS.8102 | 400 | The target server is missing from the SMS task. | Set target server parameters. |
| SMS.8103 | 400 | The target server does not exist. | Check whether the server has been deleted. |
| SMS.8104 | 400 | Failed to obtain details about the target server. | Check whether the target server was deleted. If it was not, contact technical support. |
| SMS.8105 | 400 | Failed to obtain the details about disks on the target server. | Check whether disks are attached to the target server. If yes, contact technical support. |
| SMS.8106 | 400 | Invalid information about disks on the target server. | Check whether the target disk information is correct. |
| SMS.8107 | 400 | No agent image found on the target server. | Check whether the image has been deleted. |
| SMS.8108 | 400 | Disk attachment failed. | Network request error. Retry the task or contact technical support. |
| SMS.8109 | 400 | Source server not found. | Check whether the server record has been deleted. |
| SMS.8110 | 400 | Disk detachment failed. | Network request error. Retry the task or contact technical support. |
| SMS.8111 | 400 | No disk information found. | Check whether the target disk information is correct. |
| SMS.8112 | 400 | No snapshot information found. | Check whether the snapshot exists. |
| SMS.8113 | 400 | The snapshot does not exist. | Check whether the snapshot has been deleted. |
| SMS.8114 | 400 | Failed to unlock the target server. | Check whether you have the permissions to perform this operation. |
| SMS.8115 | 400 | A maximum of 50 templates can be created. | Go to the SMS console, delete unneeded migration templates, and try again. |
| SMS.9001 | 400 | Invalid parameters. | Check whether the parameters are correct. |
| SMS.9002 | 400 | User tags are not supported. | User tags are not supported. |
| SMS.9003 | 400 | Insufficient permissions. | Obtain the required permissions. |
| SMS.9004 | 400 | Insufficient permissions to perform %s. | Obtain the required permissions. |
| SMS.9005 | 400 | Failed to bind the enterprise project. | Check whether the enterprise project exists and retry the task, or contact technical support. |
| SMS.9905 | 400 | Password query is not supported for tasks in the current state. | Query passwords only when the task is in a replicating or syncing state. |

