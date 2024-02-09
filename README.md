# **Cars-viewer**

Cars-viewer is a website that showcases information about different car models, their specifications, manufacturers, and more.


## Usage


### 1. Run Cars API

This is a simple cars API backed with NodeJS and Express. The app runs on localhost and uses port 3000.

#### Installation of required packages

- Install <a target="blank" href="http://nodejs.org">NodeJS</a>
- Install <a target="blank" href="https://www.npmjs.com/package/npm">NPM</a> package manager
- Install required packages: 
``` 
make build
```

#### Run the API

Open your terminal and navigate to **cars/api** folder

To run the API you need to execute the following command:

 ```
 make run
 ```



### 2. Run Cars server

Open another terminal and navigate to **cars** folder

To run the server you need to execute the following command:

 ```
 go run main.go
 ```


### 3. Open web interface

Open <a target="blank" href="http://localhost:8080/">http://localhost:8080/</a>

Homepage consists of

1. Header with 4 site navigation buttons
- Clicking on the icon on any page takes you to the homepage
- Back to results shows last search results
- Compare takes you to comparison page
- Wishlist takes you to a page with cars you have saved

2. Filter area
-  Category 
    - Selecting one or many categories shows cars only from those categories
        - Hold the Ctrl (Windows) or Command (Mac) button to select multiple options
        - Note that currently the API database only holds cars from 3 categories, SUV, Sedan and Truck 
- Horsepower range
    - Filter by horsepower range
- Model specification
    - Add a keyword for filtering
        - Only one keyword can be applied
  
- Click **Filter** button or press Enter to see results

3. Last viewed
    - Shows last viewed car

4. Results area
    - Initially displays all cars, after selecting filters only the resulting cars

5. Footer



