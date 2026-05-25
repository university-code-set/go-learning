package main

import "fmt"

// Student 学生类型
type Student struct {
	Name string  // 学生姓名
	Age int  // 学生年龄
	Class string  // 学生班级
}

// StudentContainer 学生容器
type StudentContainer struct {
	StudentNumber int  // 学生数量
	Students []*Student  // 学生列表
}

// NewStudentContainer 创建一个学生容器
func NewStudentContainer() *StudentContainer {
	return new(StudentContainer)
}

// PrintStudents 输出所有学生信息
func (s *StudentContainer) PrintStudents() {
	fmt.Printf("序号\t姓名\t年龄\t班级\n")
	for index, student := range s.Students {
		fmt.Printf("%d\t", index + 1)
		fmt.Printf("%s\t", student.Name)
		fmt.Printf("%d\t", student.Age)
		fmt.Printf("%s\n", student.Class)
	}
}

// AddStudent 向学生容器添加一个学生
func (s *StudentContainer) AddStudent(name string, age int, class string) *Student {
	var student = new(Student)
	student.Class = class
	student.Name = name
	student.Age = age
	s.Students = append(s.Students, student)
	s.StudentNumber += 1
	return student
}

// QueryStudentByName 通过名字查询学生信息
func (s *StudentContainer) QueryStudentByName(name string) *Student {
	for _, student := range s.Students {
		if student.Name == name {
			return student
		}
	}
	return nil
}

// QueryStudentNumber 查询学生数量
func (s *StudentContainer) QueryStudentNumber() int  {
	return s.StudentNumber
}

// DeleteStudent 删除学生信息
func (s *StudentContainer) DeleteStudent(name string) {
	var target = -1
	for index, student := range s.Students {
		if student.Name == name {
			target = index
			break
		}
	}
	if target != -1 {
		s.Students = append(s.Students[:target], s.Students[target + 1:]...)
		s.StudentNumber -= 1
		fmt.Printf("姓名为 %s 的学生删除成功！\n", name)
	} else {
		fmt.Printf("没有找到名为 %s 的学生\n", name)
	}

}

func main()  {
	var userInput int
	var container *StudentContainer
	for ;true; {
		fmt.Printf("---------学生管理系统---------\n")
		fmt.Printf("1-初始化系统\n")
		fmt.Printf("2-添加学生\n")
		fmt.Printf("3-删除学生\n")
		fmt.Printf("4-查询学生\n")
		fmt.Printf("5-输出学生信息\n")
		fmt.Printf("6-退出系统\n")
		fmt.Printf("\n请输入你的选择：")
		_, err := fmt.Scanf("%d\n", &userInput)  // Go语言的scanf和C语言不同，不能自动捕获换行，要显式捕获

		if err != nil {
			fmt.Printf("输入异常，程序强制退出！\n")
			fmt.Println("错误：", err)
			break
		}
		if userInput == 6 {
			fmt.Printf("系统安全退出！")
			break
		} else {
			if container == nil && userInput != 1 {
				fmt.Printf("请先初始化系统\n")
				continue
			}
		}
		switch userInput {
		case 1:
			container = NewStudentContainer()
			fmt.Printf("系统初始化成功！\n")
		case 2:
			var (
				name string
				age int
				class string
			)
			fmt.Printf("请分别输入学生姓名、年龄、班级（空格分割）:")
			_, err := fmt.Scanf("%s %d %s\n", &name, &age, &class)
			if err == nil {
				container.AddStudent(name, age, class)
				fmt.Printf("学生添加成功！\n")
			}
		case 3:
			var name string
			fmt.Printf("请输入要删除的学生姓名:")
			_, err := fmt.Scanf("%s\n", &name)
			if err == nil {
				container.DeleteStudent(name)
			}
		case 4:
			var name string
			fmt.Printf("请输入要查询的学生姓名:")
			_, err := fmt.Scanf("%s\n", &name)
			if err == nil {
				student := container.QueryStudentByName(name)
				if student != nil {
					fmt.Printf("查询到的学生信息：%s %d %s\n", student.Name, student.Age, student.Class)
				} else {
					fmt.Printf("查找不到该学生\n")
				}
			}
		case 5:
			container.PrintStudents()
		}
	}
}
