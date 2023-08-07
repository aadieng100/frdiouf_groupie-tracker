## Groupie Tracker
Groupie Trackers consists on receiving a given API and manipulate the data contained in it, in order to create a site, displaying the information.

- It will be given an [API](https://groupietrackers.herokuapp.com/api), that consists in four parts:

  - The first one, `artists`, containing information about some bands and artists like their name(s), image, in which year they began their activity, the date of their first album and the members.

  - The second one, `locations`, consists in their last and/or upcoming concert locations.

  - The third one, `dates`, consists in their last and/or upcoming concert dates.

  - And the last one, `relation`, does the link between all the other parts, `artists`, `dates` and `locations`.

## Run Locally

Clone the project

```bash
  git clone https://learn.zone01dakar.sn/git/frdiouf/groupie-tracker.git
```

Go to the project directory

```bash
  cd groupie-tracker
```

**Examples how to run the program:**

_make sure you are in project directory_

```bash
go run main.go or go run .
```

***Run using Docker:***

```bash
$ ./run.sh
```
***or***
```bash
$ docker image build -f Dockerfile -t groupie-tracker-docker . 
$ docker container run -p 8080:8080 --detach --name groupie-tracker groupie-tracker-docker
```

Open http://localhost:8080/ in a browser

## Author

- FRANCOIS PAPE DIOUF - frdiouf
- ABDOUL AZIZ DIENG - abdouladieng
